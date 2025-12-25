package main

import (
	"flag"
	"fmt"
	"runtime"
	"strconv"
	"syscall"

	"backend.v3/api/restful"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/graceful"
	"backend.v3/pkg/set"
	"github.com/gammazero/workerpool"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func main() {
	var host string
	flag.StringVar(&host, "host", "", "specify the `host and port` the server listening")
	var fork bool
	flag.BoolVar(&fork, "fork", false, "start the server in background")
	var reload bool
	flag.BoolVar(&reload, "reload", false, "reload the server")
	var stop bool
	flag.BoolVar(&stop, "stop", false, "stop the server")
	var pid int
	flag.IntVar(&pid, "pid", 0, "`pid` used by -reload and -stop")
	var help bool
	flag.BoolVar(&help, "help", false, "print this help message")
	flag.BoolVar(&help, "h", false, "print this help message (shorthand)")

	flag.Parse()
	if help {
		flag.Usage()
		return
	}
	if host == "" {
		host = config.Host()
	}
	config.Global().InitGlobalLogger()
	config.Global().InitEventLogger()

	// TODO enable chains
	chains := config.Chains()
	if len(chains) > 0 {
		ids := set.NewMapSet[chain.ChainId]()
		for _, ch := range chains {
			if id, err := chain.ParseChainId(ch); err == nil {
				ids.Add(id)
			}
		}
		chain.All = chain.All.Intersect(ids)
	}

	if reload {
		Reload(pid)
		return
	}
	if stop {
		Stop(pid)
		return
	}

	if pidFile := config.PidFile(); pidFile != nil {
		if err := pidFile.Truncate(0); err != nil {
			panic(err)
		}
		pidFile.Write([]byte(strconv.Itoa(syscall.Getpid())))
		pidFile.Close()
	}

	if !config.Development() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := restful.GinEngine(config.GinLog(), config.GinErrorLog(), workerpool.New(workerSize()))
	r.Use(cors.Default())
	if config.Global().Profiling {
		pprof.Register(r)
	}
	graceful.ListenAndServe(host, r, !graceful.Forked() && fork)
}

func workerSize() int {
	var size int
	if config.Master() {
		size = runtime.NumCPU() - 1
	} else {
		size = runtime.NumCPU()
	}
	if config.Syncer() {
		size *= 2
	}
	return size
}

func getPid() int {
	pidFile := config.PidFile()
	if pidFile == nil {
		panic("pid not found")
	}
	b := make([]byte, 10) // ten bytes should be enough
	n, err := pidFile.Read(b)
	if err != nil {
		panic(err)
	}
	pid, err := strconv.Atoi(string(b[:n]))
	if err != nil {
		panic(err)
	}
	return pid
}

func Reload(pid int) {
	if pid == 0 {
		pid = getPid()
	}
	fmt.Println("reloading server with pid", pid)
	if err := syscall.Kill(pid, syscall.SIGHUP); err != nil {
		panic(err)
	}
}

func Stop(pid int) {
	if pid == 0 {
		pid = getPid()
	}
	fmt.Println("stoping server with pid", pid)
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		panic(err)
	}
}
