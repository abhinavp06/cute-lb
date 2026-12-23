package chill

import (
	"cute-lb/internal/backend"
)

func diff(healthyFile, live []backend.Backend) (toAdd, toRemove []backend.Backend) {
	return subtract(healthyFile, live), subtract(live, healthyFile)
}

func subtract(from, other []backend.Backend) []backend.Backend {
	seen := make(map[string]bool, len(other))
	for _, b := range other {
		seen[b.Address()] = true
	}

	var result []backend.Backend
	for _, b := range from {
		if !seen[b.Address()] {
			result = append(result, b)
		}
	}

	return result
}
