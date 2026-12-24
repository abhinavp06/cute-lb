package hot

import (
	"log"
	"net"
	"time"
)

func sessionHandler(c client, backendAddress string) {
	dialer := net.Dialer{Timeout: 1 * time.Second, Deadline: c.deadline}
	backendConn, err := dialer.Dial("tcp", backendAddress)
	if err != nil {
		log.Println("No available backend.. closing client connection") // TODO: add reliability architecture later (writing somewhere else, holding queue, etc.)
		c.conn.Close()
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
