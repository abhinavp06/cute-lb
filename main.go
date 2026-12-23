package main

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"cute-lb/internal/backend"
	"cute-lb/internal/chill"
	"cute-lb/internal/hot"
	"cute-lb/internal/routing"

	"github.com/joho/godotenv"
)

const backendsFile = "backends.yaml"

func main() {
	log.Println("starting cute-lb")

	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal("failed to load .env: ", err)
	}

	routing.SetStrategy()

	if err := hot.RegisterBackends(backendsFile); err != nil {
		log.Fatal(err)
	}

	liveSnapshots := make(chan []backend.Backend)
	advice := chill.Spawn(backendsFile, liveSnapshots)

	if err := hot.Serve(os.Getenv("CUTE_LB_PORT"), advice, liveSnapshots); err != nil {
		log.Fatal(err)
	}
}
