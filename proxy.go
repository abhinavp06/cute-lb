package main

import (
	"log"
	"net"
	"net/http"
	"net/url"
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

var proxyHealthPingClient = &http.Client{
	Timeout: 50 * time.Millisecond,
}

// TODO: return a true or false status for registration / deregistration feature
func proxyHealthPing(backendHost string, backendHealthPort int, backendHealthRoute string) {
	backendURL := url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(backendHost, strconv.Itoa(backendHealthPort)),
		Path:   backendHealthRoute,
	}

	// TODO: backend metrics can be scraped in the health ping itself
	resp, err := proxyHealthPingClient.Get(backendURL.String())
	if err != nil || resp.StatusCode != 200 {
		log.Printf("Backend %s unhealthy", backendURL.String())
	}
	if err == nil {
		resp.Body.Close()
	}
}

func InitProxyPinger() {
	for _, val := range Registry.Backends {
		proxyHealthPing(val.Host, val.HealthPort, val.HealthRoute)
	}
}

func ProxyPinger() {
	// ping synchronously with harsh timeout
	// TODO: thihnk async
	for {
		for _, val := range Registry.Backends {
			proxyHealthPing(val.Host, val.HealthPort, val.HealthRoute)
		}
		// simulate periodic pinging
		// TODO: stoppable on deregister or shutdown
		time.Sleep(30 * time.Second)
	}

}
