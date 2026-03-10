package main

import (
	"log"

	"buildlab/internal/app"
)

func main() {
	server, err := app.NewServer()
	if err != nil {
		log.Fatalf("unable to initialize BuildLab: %v", err)
	}

	if err := server.Run(); err != nil {
		log.Fatalf("unable to run BuildLab: %v", err)
	}
}
