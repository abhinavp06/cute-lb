package main

import (
	"errors"
	"io/fs"
	"log"
	"os"

	"cute-lb/internal/hot"
	"cute-lb/internal/routing"

	"github.com/joho/godotenv"
)

func main() {
	log.Println("starting cute-lb")

	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal("failed to load .env: ", err)
	}

	routing.SetStrategy()

	if err := hot.RegisterBackends("backends.yaml"); err != nil {
		log.Fatal(err)
	}

	if err := hot.Serve(os.Getenv("CUTE_LB_PORT")); err != nil {
		log.Fatal(err)
	}
}
