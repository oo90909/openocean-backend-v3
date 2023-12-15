package main

import (
	"backend.v3/api/restful"
	"github.com/gin-contrib/cors"
)

func main() {
	r := restful.GinEngine()
	r.Use(cors.Default())
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
