// TODO
// 0. Common assignment patterns (e.g. round robin, least connections, etc.)
// 1. Flow control: read vs write speed differences
// 2. Admission control: holding queue for clients waiting for a free backend
// 3. Membership control: register/deregister backends

package main

import (
	"errors"
	"io/fs"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
)

var backendRegister = &BackendRegister{
	backendAddresses: []string{":8081", ":8082"}, // TODO: add function to accept and add new backends here
	lastUsedIndex:    -1,
}

func main() {
	log.Print("starting cute-lb")

	// .env is optional: variables may come from the environment instead (e.g. Docker -e, Helm env).
	// Any other error (e.g. a malformed .env) is still fatal.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal("failed to load .env: ", err)
	}

	portListener, err := net.Listen("tcp", ":"+os.Getenv("CUTE_LB_PORT"))
	if err != nil {
		log.Fatal("Failed to create listener on :" + os.Getenv("CUTE_LB_PORT"))
	}

	log.Print("cute-lb started")

	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		backendAddress := Acquire(backendRegister)
		if backendAddress == "" {
			log.Println("No available backend.. closing client connection")
			clientConnection.Close()
			continue
		}

		go SessionHandler(clientConnection, backendAddress)
	}
}
