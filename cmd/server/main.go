package main

import (
	"log"

	"go-test-gin/internal/httpserver"
)

func main() {
	r := httpserver.SetupRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
