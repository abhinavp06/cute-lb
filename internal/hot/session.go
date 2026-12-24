package hot

import (
	"io"
	"log"
	"net"
	"sync"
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

	var pipes sync.WaitGroup
	pipes.Go(func() { pipe(c.conn, backendConn) })
	pipes.Go(func() { pipe(backendConn, c.conn) })
	pipes.Wait()

	c.conn.Close()
	backendConn.Close()
}

func pipe(src net.Conn, dst net.Conn) {
	buf := make([]byte, 4096)

	for {
		n, err := src.Read(buf)
		if err == io.EOF {
			dst.(*net.TCPConn).CloseWrite()
			return
		}
		if err != nil {
			log.Println("error while reading from source connection: ", err)
			src.Close()
			dst.Close()
			return
		}

		if _, err := dst.Write(buf[:n]); err != nil {
			log.Printf("write failure => %v", err)
			src.Close()
			dst.Close()
			return
		}
	}
}
