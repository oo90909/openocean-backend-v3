package main

import (
	"runtime"

	"backend.v3/api/restful"
	"github.com/gammazero/workerpool"
	"github.com/gin-contrib/cors"
)

func main() {
	r := restful.GinEngine(workerpool.New(runtime.NumCPU() - 1))
	r.Use(cors.Default())
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
