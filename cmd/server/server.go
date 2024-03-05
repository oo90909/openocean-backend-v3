package main

import (
	"flag"
	"io"
	"os"
	"runtime"

	"backend.v3/api/restful"
	"backend.v3/config"
	"github.com/gammazero/workerpool"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	var host string
	flag.StringVar(&host, "host", "", "specify the `host and port` the server listening")
	var ginout string
	flag.StringVar(&ginout, "gin", "", "specify the `path` of server access log file")
	var fork bool
	flag.BoolVar(&fork, "fork", false, "if start the server in background")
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
	if ginout != "" {
		gin.DisableConsoleColor()
		if f, err := os.OpenFile(ginout, os.O_RDWR|os.O_CREATE, 0755); err == nil {
			gin.DefaultWriter = io.MultiWriter(f)
			gin.DefaultErrorWriter = gin.DefaultWriter
		}
	}
	config.Global().InitGlobalLogger() // TODO init logger

	if config.Production() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := restful.GinEngine(workerpool.New(runtime.NumCPU() - 1))
	r.Use(cors.Default())
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
	// graceful.ListenAndServe(host, r, !graceful.Forked() && fork)
}
