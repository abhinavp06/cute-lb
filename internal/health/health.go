package health

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"cute-lb/internal/backend"
)

var client = &http.Client{
	Timeout: 500 * time.Millisecond,
}

func Check(b backend.Backend) bool {
	backendURL := url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(b.Host, strconv.Itoa(b.HealthPort)),
		Path:   b.HealthRoute,
	}

	// TODO: backend metrics can be scraped in the health ping itself
	resp, err := client.Get(backendURL.String())
	if err == nil {
		resp.Body.Close()
	}
	if err != nil || resp.StatusCode != 200 {
		log.Printf("Backend %s unhealthy", backendURL.String())
		return false
	}

	return true
}

func CheckAll(backends []backend.Backend) []backend.Backend {
	var healthy []backend.Backend
	for _, b := range backends {
		if Check(b) {
			healthy = append(healthy, b)
		}
	}
	return healthy
}
