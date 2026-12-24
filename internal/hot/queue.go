package hot

import (
	"log"
	"slices"
	"time"
)

const maxQueued = 1024

var queue []client

func hold(c client) {
	if len(queue) >= maxQueued {
		log.Println("holding queue is full.. closing client connection")
		c.conn.Close()
		return
	}

	queue = append(queue, c)
}

func release(retries chan<- client) {
	waiting := queue
	queue = nil

	for _, c := range waiting {
		c.failures = 0
		assign(c, retries)
	}
}

func dropExpired() {
	queue = slices.DeleteFunc(queue, func(c client) bool {
		if time.Now().Before(c.deadline) {
			return false
		}

		log.Println("client waited too long.. closing client connection")
		c.conn.Close()
		return true
	})
}
