package hot

import (
	"fmt"
	"log"
	"net"
	"slices"

	"cute-lb/internal/backend"
	"cute-lb/internal/config"
	"cute-lb/internal/health"
	"cute-lb/internal/routing"
)

// TODO: emit events on add/remove later (metrics, etc.)
type register struct {
	backends      []backend.Backend
	lastUsedIndex int
}

var registry register

func RegisterBackends(path string) error {
	backends, err := config.Load(path)
	if err != nil {
		return err
	}

	registry.backends = health.CheckAll(backends)
	registry.lastUsedIndex = -1

	return nil
}

func Serve(port string, advice <-chan backend.RegistryAdvice, liveSnapshots chan<- []backend.Backend) error {
	portListener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to create listener on :%s: %w", port, err)
	}

	log.Print("cute-lb started")

	clients := make(chan net.Conn)
	go acceptClients(portListener, clients)

	for {
		select {
		case clientConnection := <-clients:
			backendAddress := acquire()
			if backendAddress == "" {
				log.Println("No available backend.. closing client connection")
				clientConnection.Close()
				continue
			}

			go sessionHandler(clientConnection, backendAddress)
		case a := <-advice:
			apply(a)
		case liveSnapshots <- slices.Clone(registry.backends):
		}
	}
}

func acceptClients(portListener net.Listener, clients chan<- net.Conn) {
	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		clients <- clientConnection
	}
}

func apply(a backend.RegistryAdvice) {
	sameAddress := func(b backend.Backend) bool {
		return b.Address() == a.Backend.Address()
	}
	registered := slices.ContainsFunc(registry.backends, sameAddress)

	switch {
	case a.Action == backend.Add && !registered:
		registry.backends = append(registry.backends, a.Backend)
		log.Printf("HOT: added %s (%s)", a.Backend.Name, a.Backend.Address())
	case a.Action == backend.Remove && registered:
		registry.backends = slices.DeleteFunc(registry.backends, sameAddress)
		log.Printf("HOT: removed %s (%s)", a.Backend.Name, a.Backend.Address())
	}
}

func acquire() string {
	backendCount := len(registry.backends)
	if backendCount == 0 {
		return ""
	}

	index := routing.NextIndex(backendCount, registry.lastUsedIndex)
	registry.lastUsedIndex = index

	return registry.backends[index].Address()
}
