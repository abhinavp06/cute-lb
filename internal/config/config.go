package config

import (
	"errors"
	"fmt"
	"os"

	"cute-lb/internal/backend"

	"gopkg.in/yaml.v3"
)

type file struct {
	Services []backend.Backend
}

func Load(path string) ([]backend.Backend, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading backend config file: %w", err)
	}

	var cfg file
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("error parsing yaml: %w", err)
	}

	if len(cfg.Services) == 0 {
		return nil, errors.New("no backend services found in config, please update your backends.yaml")
	}

	seen := make(map[string]string, len(cfg.Services))
	for _, b := range cfg.Services {
		if first, ok := seen[b.Address()]; ok {
			return nil, fmt.Errorf("duplicate backend address %s: used by %q and %q", b.Address(), first, b.Name)
		}
		seen[b.Address()] = b.Name
	}

	return cfg.Services, nil
}
