package chill

import (
	"log"
	"time"

	"cute-lb/internal/backend"
	"cute-lb/internal/config"
	"cute-lb/internal/health"
)

const (
	interval = 30 * time.Second
	minGap   = 200 * time.Millisecond
)

// TODO: improve resilience so hot can trust the advice more (retries, thresholds, etc.)
func Spawn(path string, liveSnapshots <-chan []backend.Backend, waiting <-chan struct{}) (<-chan backend.RegistryAdvice, <-chan struct{}) {
	advice := make(chan backend.RegistryAdvice)
	roundDone := make(chan struct{})

	go func() {
		for {
			select {
			case <-time.After(interval):
			case <-waiting:
			}

			round(path, liveSnapshots, advice)
			roundDone <- struct{}{}

			time.Sleep(minGap)
		}
	}()

	return advice, roundDone
}

func round(path string, liveSnapshots <-chan []backend.Backend, advice chan<- backend.RegistryAdvice) {
	backends, err := config.Load(path)
	if err != nil {
		log.Println("CHILL: skipping round:", err)
		return
	}

	// TODO: backends are pinged one by one, so with slow or many backends a round can outlast the interval. Ping in parallel
	healthy := health.CheckAll(backends)
	toAdd, toRemove := diff(healthy, <-liveSnapshots)

	for _, b := range toAdd {
		log.Printf("CHILL: advising add %s (%s)", b.Name, b.Address())
		advice <- backend.RegistryAdvice{Action: backend.Add, Backend: b}
	}
	for _, b := range toRemove {
		log.Printf("CHILL: advising remove %s (%s)", b.Name, b.Address())
		advice <- backend.RegistryAdvice{Action: backend.Remove, Backend: b}
	}
}
