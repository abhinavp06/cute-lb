package main

import "math/rand/v2"

func RandomRouter(backendCount int) int {
	return rand.IntN(backendCount)
}

func RoundRobinRouter(backendCount int, lastUsedIndex int) int {
	return (lastUsedIndex + 1) % backendCount
}
