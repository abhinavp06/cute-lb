package main

import (
	"errors"
	"io/fs"
	"log"
	"os"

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

	live, err := hot.RegisterBackends(backendsFile)
	if err != nil {
		log.Fatal(err)
	}

	advice := chill.Spawn(backendsFile, live)

	if err := hot.Serve(os.Getenv("CUTE_LB_PORT"), advice); err != nil {
		log.Fatal(err)
	}
}
