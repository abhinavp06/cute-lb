// TODO
// 0. Common assignment patterns (e.g. round robin, etc.) ✅
// 1. Flow control: read vs write speed differences
// 2. Admission control: holding queue for clients waiting for a free backend
// **3. Membership control: register/deregister backends**

package main

import (
	"errors"
	"io/fs"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	log.Println("starting cute-lb")

	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatal("failed to load .env: ", err)
	}

	SetRoutingStrategy()

	// ?? For now, let the load balancer wait till allp ings finish
	// TODO: optimize by using async pings when on TODO #2
	RegisterBackends()

	portListener, err := net.Listen("tcp", ":"+os.Getenv("CUTE_LB_PORT"))
	if err != nil {
		log.Fatal("Failed to create listener on :" + os.Getenv("CUTE_LB_PORT"))
	}

	log.Print("cute-lb started")

	// main hot loop
	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		backendAddress := Acquire()
		if backendAddress == "" {
			log.Println("No available backend.. closing client connection")
			clientConnection.Close()
			continue
		}

		go SessionHandler(clientConnection, backendAddress)
	}
}
