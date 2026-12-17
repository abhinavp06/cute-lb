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
	case "ROUND_ROBIN":
		return true
	default:
		return false
	}
}

func SetRoutingStrategy() {
	routingStrategy = os.Getenv("CUTE_LB_ROUTING_ALGORITHM")

	if !validateRoutingStrategy() {
		log.Fatalf("Invalid routing strategy set %s (valid: RANDOM) Please check your .env!", routingStrategy)
	}
}

func GetRoutingIndex() int {
	switch routingStrategy {
	case "RANDOM":
		return RandomRouter(len(Registry.Backends))
	case "ROUND_ROBIN":
		return RoundRobinRouter(len(Registry.Backends), Registry.lastUsedIndex)
	default:
		return 0
	}
}
