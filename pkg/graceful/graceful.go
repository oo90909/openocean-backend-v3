package graceful

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"backend.v3/config"
	"github.com/rs/zerolog"
)

const (
	envForked      = "GRACEFUL_FORKED"
	envSocketOrder = "GRACEFUL_SOCKET_ORDER"
)

const (
	stateInit uint8 = iota
	stateRunning
	stateShuttingDown
	stateShutdown
)

var (
	hooked = []os.Signal{
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
	}
)

func Forked() bool {
	return os.Getenv(envForked) != ""
}

type global struct {
	mu       sync.RWMutex
	runnings []*gracefulServer
	forked   bool
	pid      int
}

var g *global

func init() {
	g = &global{
		runnings: make([]*gracefulServer, 0),
		pid:      syscall.Getpid(),
	}
}

type gracefulServer struct {
	*http.Server
	Listener net.Listener

	forked    bool
	socketPtr uintptr
	wg        sync.WaitGroup
	sig       chan os.Signal
	mu        sync.RWMutex
	state     uint8
	logger    zerolog.Logger
}

func NewServer(addr string, handler http.Handler) *gracefulServer {
	return NewServerWithCustomizer(addr, handler, nil)
}

func NewServerWithCustomizer(addr string, handler http.Handler, customizer func(*http.Server) *http.Server) *gracefulServer {
	g.mu.Lock()
	defer g.mu.Unlock()

	socketPtr := len(g.runnings)
	orders := os.Getenv(envSocketOrder)
	if orders != "" {
		for i, order := range strings.Split(orders, ",") {
			if order == addr {
				socketPtr = i
			}
		}
	}

	srv := &gracefulServer{
		Server:    &http.Server{Addr: addr, Handler: handler},
		forked:    Forked(),
		socketPtr: uintptr(socketPtr + 3),
		sig:       make(chan os.Signal),
		logger:    config.GlobalLogger().With().Str("scope", "graceful").Int("pid", g.pid).Logger(),
	}
	if customizer != nil {
		srv.Server = customizer(srv.Server)
	}
	g.runnings = append(g.runnings, srv)

	return srv
}

func ListenAndServe(addr string, handler http.Handler, fork bool) error {
	server := NewServer(addr, handler)
	return server.ListenAndServe(fork)
}

func (srv *gracefulServer) ListenAndServe(fork bool) (err error) {
	addr := srv.Addr
	if addr == "" {
		addr = ":http"
	}

	go srv.handleSignals()

	l, err := srv.listener(addr)
	if err != nil {
		srv.logger.Error().Str("in", "ListenAndServe").Bool("fork", fork).Err(err).Msg("failed to get listener")
		return
	}
	srv.Listener = &gracefulListener{Listener: l, server: srv}

	if srv.forked {
		syscall.Kill(syscall.Getppid(), syscall.SIGTERM)
	}

	if fork {
		if err = srv.fork(); err != nil {
			srv.logger.Error().Str("in", "ListenAndServe").Bool("fork", fork).Err(err).Msg("failed to fork")
		}
	} else {
		if err = srv.Serve(); err != nil && err != http.ErrServerClosed {
			srv.logger.Error().Str("in", "ListenAndServe").Bool("fork", fork).Err(err).Msg("failed to serve")
		}
	}
	return
}

func (srv *gracefulServer) Serve() error {
	defer srv.logger.Info().Str("in", "Serve").Msg("finished")
	srv.setState(stateRunning)
	err := srv.Server.Serve(srv.Listener)
	srv.logger.Info().Str("in", "Serve").Msg("waiting for connections to finish")
	srv.wg.Wait()
	srv.setState(stateShutdown)
	return err
}

func (srv *gracefulServer) State() uint8 {
	srv.mu.RLock()
	defer srv.mu.RUnlock()
	return srv.state
}

func (srv *gracefulServer) setState(state uint8) {
	srv.mu.Lock()
	defer srv.mu.Unlock()
	srv.state = state
}

func (srv *gracefulServer) listener(addr string) (l net.Listener, err error) {
	if srv.forked {
		g.mu.RLock()
		defer g.mu.RUnlock()

		f := os.NewFile(srv.socketPtr, "")
		l, err = net.FileListener(f)
		return
	}
	l, err = net.Listen("tcp", addr)
	return
}

func (srv *gracefulServer) handleSignals() {
	signal.Notify(srv.sig, hooked...)

	for sig := range srv.sig {
		switch sig {
		case syscall.SIGHUP:
			srv.logger.Info().Str("in", "handleSignals").Msg("received SIGHUP and start forking")
			err := srv.fork()
			if err != nil {
				srv.logger.Error().Str("in", "handleSignals").Err(err).Msg("failed to fork")
			}
		case syscall.SIGINT:
			srv.logger.Info().Str("in", "handleSignals").Msg("received SIGINT and shutdown")
			srv.shutdown()
		case syscall.SIGTERM:
			srv.logger.Info().Str("in", "handleSignals").Msg("received SIGTERM and shutdown")
			srv.shutdown()
		default:
		}
	}
}

func (srv *gracefulServer) shutdown() {
	if srv.State() != stateRunning {
		return
	}
	srv.setState(stateShuttingDown)
	srv.SetKeepAlivesEnabled(false) // disable keep-alives on existing connections

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		srv.logger.Error().Str("in", "shutdown").Err(err).Send()
		// graceful shutdown failed, try force closing
		if err = srv.Close(); err != nil {
			srv.logger.Error().Str("in", "close").Err(err).Send()
		}
	}
}

func (srv *gracefulServer) fork() (err error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.forked {
		return errors.New("child process already forked")
	}
	g.forked = true

	files := make([]*os.File, len(g.runnings))
	orders := make([]string, len(g.runnings))
	for i, r := range g.runnings {
		files[i] = r.Listener.(*gracefulListener).File()
		orders[i] = r.Addr
	}
	env := append(os.Environ(), fmt.Sprintf("%s=1", envForked))
	if len(g.runnings) > 0 {
		env = append(env, fmt.Sprintf("%s=%s", envSocketOrder, strings.Join(orders, ",")))
	}

	path := os.Args[0]
	var args []string
	if len(os.Args) > 1 {
		args = os.Args[1:]
	}
	cmd := exec.Command(path, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.ExtraFiles = files
	cmd.Env = env
	return cmd.Start()
}

type gracefulListener struct {
	net.Listener
	server *gracefulServer
}

func (l *gracefulListener) Accept() (conn net.Conn, err error) {
	tc, err := l.Listener.(*net.TCPListener).AcceptTCP()
	if err != nil {
		return
	}
	tc.SetKeepAlive(true)
	tc.SetKeepAlivePeriod(30 * time.Second)
	conn = gracefulConn{Conn: tc, server: l.server}
	l.server.wg.Add(1)
	return
}

func (l *gracefulListener) Close() error {
	return l.Listener.Close()
}

func (l *gracefulListener) File() *os.File {
	f, _ := l.Listener.(*net.TCPListener).File()
	return f
}

type gracefulConn struct {
	net.Conn
	server *gracefulServer
}

func (c gracefulConn) Close() (err error) {
	defer func() {
		recover() // ignore the waitgroup panic
	}()
	err = c.Conn.Close()
	c.server.wg.Done()
	return
}
