package chill

import (
	"log"
	"time"

	"cute-lb/internal/backend"
	"cute-lb/internal/config"
	"cute-lb/internal/health"
)

const interval = 30 * time.Second

func Spawn(path string, live []backend.Backend) {
	for {
		time.Sleep(interval)
		round(path, live)
	}
}

func round(path string, live []backend.Backend) {
	backends, err := config.Load(path)
	if err != nil {
		log.Println("CHILL: skipping round:", err)
		return
	}

	// TODO: backends are pinged one by one, so with slow or many backends a round can outlast the interval. Ping in parallel
	toAdd, toRemove := diff(health.CheckAll(backends), live)

	for _, b := range toAdd {
		log.Printf("CHILL: would add %s (%s)", b.Name, b.Address())
	}
	for _, b := range toRemove {
		log.Printf("CHILL: would remove %s (%s)", b.Name, b.Address())
	}
}
