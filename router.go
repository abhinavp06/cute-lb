package main

import (
	"log"
	"os"
)

var routingStrategy string

func validateRoutingStrategy() bool {
	switch routingStrategy {
	case "RANDOM":
		return true
	default:
		return false
	}
}

func InitiateRouter() {
	routingStrategy = os.Getenv("CUTE_LB_ROUTING_ALGORITHM")

	if !validateRoutingStrategy() {
		log.Fatalf("Invalid routing strategy set %s (valid: RANDOM) Please check your .env!", routingStrategy)
	}
}

func GetRoutingIndex(backendCount int) int {
	switch routingStrategy {
	case "RANDOM":
		return RandomRouter(backendCount)
	default:
		return 0
	}
}
