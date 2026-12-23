package routing

import (
	"log"
	"math/rand/v2"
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

func SetStrategy() {
	routingStrategy = os.Getenv("CUTE_LB_ROUTING_ALGORITHM")

	if !validateRoutingStrategy() {
		log.Fatalf("Invalid routing strategy set %s (valid: RANDOM) Please check your .env!", routingStrategy)
	}
}

func NextIndex(backendCount int, lastUsedIndex int) int {
	switch routingStrategy {
	case "RANDOM":
		return randomRouter(backendCount)
	case "ROUND_ROBIN":
		return roundRobinRouter(backendCount, lastUsedIndex)
	default:
		return 0
	}
}

// ROUTING ALGORITHMS
func randomRouter(backendCount int) int {
	return rand.IntN(backendCount)
}

func roundRobinRouter(backendCount int, lastUsedIndex int) int {
	return (lastUsedIndex + 1) % backendCount
}
