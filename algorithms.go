package main

import "math/rand/v2"

func RandomRouter(backendCount int) int {
	return rand.IntN(backendCount)
}
