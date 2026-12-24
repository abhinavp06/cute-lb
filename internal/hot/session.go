package hot

import (
	"log"
	"net"
	"time"
)

func sessionHandler(c client, backendAddress string, retries chan<- client) {
	dialer := net.Dialer{Timeout: 1 * time.Second, Deadline: c.deadline}
	backendConn, err := dialer.Dial("tcp", backendAddress)
	if err != nil {
		log.Printf("failed to dial %s: %v", backendAddress, err)
		c.failures++
		retries <- c
		return
	}

	go pipe(c.conn, backendConn)
	go pipe(backendConn, c.conn)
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
