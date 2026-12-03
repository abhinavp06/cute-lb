// TODO
// 0. Common assignment patterns (e.g. round robin, least connections, etc.)
// 1. Flow control: read vs write speed differences
// 2. Admission control: holding queue for clients waiting for a free backend
// 3. Membership control: register/deregister backends

package main

import (
	"log"
	"net"
)

type BackendRegister struct {
	backendAddresses []string
	lastUsedIndex    int
}

var backendRegister = &BackendRegister{
	backendAddresses: []string{"127.0.0.1:8081", "127.0.0.1:8082"}, // TODO: add function to accept and add new backends here
	lastUsedIndex:    -1,
}

func main() {
	log.Print("starting cute-lb")

	portListener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal("Failed to create listener on 127.0.0.1:8080")
	}

	log.Print("cute-lb started")

	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		backendAddress := getAvlBackendAddress()
		if backendAddress == "" {
			log.Println("No available backend.. closing client connection")
			clientConnection.Close()
			continue
		}

		go sessionHandler(clientConnection, backendAddress)
	}
}

func getAvlBackendAddress() string {
	if len(backendRegister.backendAddresses) == 0 {
		return ""
	}

	backendRegister.lastUsedIndex = (backendRegister.lastUsedIndex + 1) % len(backendRegister.backendAddresses)
	return backendRegister.backendAddresses[backendRegister.lastUsedIndex]
}

func createBackendConnection(backendAddress string) (net.Conn, error) {
	backendConn, err := net.Dial("tcp", backendAddress)
	if err != nil {
		return nil, err
	}

	return backendConn, nil
}

func pipe(src net.Conn, dst net.Conn) {
	defer src.Close()
	defer dst.Close()

	buf := make([]byte, 4096)

	for {
		n, err := src.Read(buf)
		if err != nil {
			log.Println("error while reading from source connection: ", err)
			return
		}

		if _, err := dst.Write(buf[:n]); err != nil {
			log.Printf("write failure => %v", err)
			return
		}
	}
}

func sessionHandler(clientConn net.Conn, backendAddress string) {
	backendConn, err := createBackendConnection(backendAddress)

	if err != nil {
		log.Println("No available backend.. closing client connection") // TODO: add reliability architecture later (writing somewhere else, holding queue, etc.)
		clientConn.Close()
		return
	}

	// start client->backend and backend->client
	go pipe(clientConn, backendConn)
	go pipe(backendConn, clientConn)
}
