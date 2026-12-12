package main

import "github.com/baophung020394/go/internal/router"

func main() {
	r := router.NewRouter()

	r.Run(":8002")
}
