// TODO
// 1. backend connection lifecycle (admission, release)
// 2. health monitoring of backends

package main

import (
	"log"
	"net"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type BackendRegisterServiceConfig struct {
	Name string `yaml:"name"`
	Port int    `yaml:"port"`
	Host string `yaml:"host"`
}

type BackendRegisterConfig struct {
	Services []BackendRegisterServiceConfig
}

type BackendRegister struct {
	Backends      []BackendRegisterServiceConfig
	lastUsedIndex int
}

var backendRegister BackendRegister

func RegisterBackends() {
	backendRegister.lastUsedIndex = -1

	// parse yaml
	data, err := os.ReadFile("backends.yaml")
	if err != nil {
		log.Fatalf("error reading backend config file: %v", err)
	}

	var cfg BackendRegisterConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("error parsing yaml: %v", err)
	}

	if len(cfg.Services) == 0 {
		log.Fatal("No backend services found in config. Please update your backends.yaml")
	}

	// add backends to the register
	backendRegister.Backends = cfg.Services
}

func Acquire() string {
	if len(backendRegister.Backends) == 0 {
		return ""
	}

	backendRegister.lastUsedIndex = (backendRegister.lastUsedIndex + 1) % len(backendRegister.Backends)

	availableBackend := backendRegister.Backends[backendRegister.lastUsedIndex]
	return net.JoinHostPort(availableBackend.Host, strconv.Itoa(availableBackend.Port))
}

func CreateBackendConnection(backendAddress string) (net.Conn, error) {
	backendConn, err := net.Dial("tcp", backendAddress)
	if err != nil {
		return nil, err
	}

	return backendConn, nil
}
