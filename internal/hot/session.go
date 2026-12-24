package hot

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
	"time"
)

var idleTimeout = 5 * time.Minute

func SetIdleTimeout() error {
	value := os.Getenv("CUTE_LB_IDLE_TIMEOUT_MS")
	if value == "" {
		return nil
	}

	ms, err := strconv.Atoi(value)
	if err != nil || ms <= 0 {
		return fmt.Errorf("invalid CUTE_LB_IDLE_TIMEOUT_MS %q, must be a positive number", value)
	}

	idleTimeout = time.Duration(ms) * time.Millisecond
	return nil
}

func sessionHandler(c client, backendAddress string, retries chan<- client) {
	dialer := net.Dialer{Timeout: 1 * time.Second, Deadline: c.deadline}
	backendConn, err := dialer.Dial("tcp", backendAddress)
	if err != nil {
		log.Printf("failed to dial %s: %v", backendAddress, err)
		c.failures++
		retries <- c
		return
	}

	idle := time.AfterFunc(idleTimeout, func() {
		log.Printf("no bytes moved for %s.. closing session with %s", idleTimeout, backendAddress)
		c.conn.Close()
		backendConn.Close()
	})

	var pipes sync.WaitGroup
	pipes.Go(func() { pipe(c.conn, backendConn, idle) })
	pipes.Go(func() { pipe(backendConn, c.conn, idle) })
	pipes.Wait()

	idle.Stop()

	c.conn.Close()
	backendConn.Close()
}

func pipe(src net.Conn, dst net.Conn, idle *time.Timer) {
	buf := make([]byte, 4096)

	for {
		n, err := src.Read(buf)
		if err == io.EOF {
			dst.(*net.TCPConn).CloseWrite()
			return
		}
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				log.Println("error while reading from source connection: ", err)
			}
			src.Close()
			dst.Close()
			return
		}

		idle.Reset(idleTimeout)

		if _, err := dst.Write(buf[:n]); err != nil {
			if !errors.Is(err, net.ErrClosed) {
				log.Printf("write failure => %v", err)
			}
			src.Close()
			dst.Close()
			return
		}
		idle.Reset(idleTimeout)
	}
}
