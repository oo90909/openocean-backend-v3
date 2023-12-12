package main

import (
	"backend.v3/api/restful"
)

func main() {
	r := restful.GinEngine()
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
