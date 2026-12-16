package main

import (
	"log"
	"net"
	"time"
)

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

func SessionHandler(clientConn net.Conn, backendAddress string) {
	backendConn, err := CreateBackendConnection(backendAddress)

	if err != nil {
		log.Println("No available backend.. closing client connection") // TODO: add reliability architecture later (writing somewhere else, holding queue, etc.)
		clientConn.Close()
		return
	}

	// start client->backend and backend->client
	go pipe(clientConn, backendConn)
	go pipe(backendConn, clientConn)
}

func ProxyPinger() {
	// ping synchronously with harsh timeout
	// TODO: thihnk async
	for i, val := range Registry.Backends {
		ping()
		// simulate periodic pinging
		// TODO: stoppable on deregister or shutdown
		time.Sleep(30 * time.Second)
	}
}
