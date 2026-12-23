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

func RegisterBackends(path string) ([]backend.Backend, error) {
	backends, err := config.Load(path)
	if err != nil {
		return nil, err
	}

	registry.backends = health.CheckAll(backends)
	registry.lastUsedIndex = -1

	return slices.Clone(registry.backends), nil
}

func Serve(port string, advice <-chan backend.RegistryAdvice) error {
	portListener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to create listener on :%s: %w", port, err)
	}

	log.Print("cute-lb started")

	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		backendAddress := acquire()
		if backendAddress == "" {
			log.Println("No available backend.. closing client connection")
			clientConnection.Close()
			continue
		}

		go sessionHandler(clientConnection, backendAddress)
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
