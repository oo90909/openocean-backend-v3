package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"syscall"

	"backend.v3/api/restful"
	"backend.v3/config"
	"backend.v3/pkg/graceful"
	"github.com/gammazero/workerpool"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	var host string
	flag.StringVar(&host, "host", "", "specify the `host and port` the server listening")
	var fork bool
	flag.BoolVar(&fork, "fork", false, "if start the server in background")
	var reload bool
	flag.BoolVar(&reload, "reload", false, "if reload the server")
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

	if reload {
		Reload()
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
	r := restful.GinEngine(config.GinLog(), config.GinErrorLog(), workerpool.New(runtime.NumCPU()-1))
	r.Use(cors.Default())
	graceful.ListenAndServe(host, r, !graceful.Forked() && fork)
}

func Reload() {
	pidFile := config.PidFile()
	if pidFile == nil {
		fmt.Fprintln(os.Stderr, "pid not found")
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
	fmt.Println("reloading server with pid", pid)
	err = syscall.Kill(pid, syscall.SIGHUP)
	if err != nil {
		panic(err)
	}
}
