package hot

import (
	"fmt"
	"log"
	"net"
	"slices"
	"time"

	"cute-lb/internal/backend"
	"cute-lb/internal/config"
	"cute-lb/internal/health"
	"cute-lb/internal/routing"
)

const connectWithin = 5 * time.Second

type client struct {
	conn     net.Conn
	deadline time.Time
	failures int
}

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

func Serve(port string, advice <-chan backend.RegistryAdvice, roundDone <-chan struct{}, liveSnapshots chan<- []backend.Backend, waiting chan<- struct{}) error {
	portListener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to create listener on :%s: %w", port, err)
	}

	log.Print("cute-lb started")

	clients := make(chan client)
	retries := make(chan client)
	go acceptClients(portListener, clients)

	ticker := time.NewTicker(100 * time.Millisecond)

	for {
		var tick <-chan time.Time
		var nudge chan<- struct{}
		if len(queue) > 0 {
			tick = ticker.C
			nudge = waiting
		}

		select {
		case c := <-clients:
			assign(c, retries)
		case c := <-retries:
			if c.failures > 1 {
				hold(c)
				continue
			}

			assign(c, retries)
		case a := <-advice:
			apply(a)
		case <-roundDone:
			if len(registry.backends) > 0 {
				release(retries)
			}
		case <-tick:
			dropExpired()
		case nudge <- struct{}{}:
		case liveSnapshots <- slices.Clone(registry.backends):
		}
	}
}

func assign(c client, retries chan<- client) {
	backendAddress := acquire()
	if backendAddress == "" {
		hold(c)
		return
	}

	go sessionHandler(c, backendAddress, retries)
}

func acceptClients(portListener net.Listener, clients chan<- client) {
	for {
		clientConnection, err := portListener.Accept()
		if err != nil {
			log.Println("failed to accept connection from client", err)
			continue
		}

		clients <- client{conn: clientConnection, deadline: time.Now().Add(connectWithin)}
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
