package main

import (
	"log"
	"net"
	"net/http"
	"strconv"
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

// TODO: return a true or false status for registration / deregistration feature
func proxyHealthPing(backendHost string, backendHealthPort int, backendHealthRoute string) {
	backendUrl := net.JoinHostPort(backendHost, strconv.Itoa(backendHealthPort)) + backendHealthRoute

	resp, err := http.Post(backendUrl, "", nil)
	if err != nil || resp.StatusCode != 200 {
		log.Printf("Backend %s unhealthy", backendUrl)
	}
}

func ProxyPinger() {
	// ping synchronously with harsh timeout
	// TODO: thihnk async
	for _, val := range Registry.Backends {
		proxyHealthPing(val.Host, val.HealthPort, val.HealthRoute)
		// simulate periodic pinging
		// TODO: stoppable on deregister or shutdown
		time.Sleep(30 * time.Second)
	}
}
