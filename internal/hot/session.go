package hot

import (
	"log"
	"net"
)

func sessionHandler(clientConn net.Conn, backendAddress string) {
	backendConn, err := net.Dial("tcp", backendAddress)
	if err != nil {
		log.Println("No available backend.. closing client connection") // TODO: add reliability architecture later (writing somewhere else, holding queue, etc.)
		clientConn.Close()
		return
	}

	go pipe(clientConn, backendConn)
	go pipe(backendConn, clientConn)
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
