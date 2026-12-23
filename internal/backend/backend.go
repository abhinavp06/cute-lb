package backend

import (
	"net"
	"strconv"
)

type Backend struct {
	Name        string `yaml:"name"`
	Port        int    `yaml:"port"`
	Host        string `yaml:"host"`
	HealthPort  int    `yaml:"healthPort"`
	HealthRoute string `yaml:"healthRoute"`
}

func (b Backend) Address() string {
	return net.JoinHostPort(b.Host, strconv.Itoa(b.Port))
}

type Action string

const (
	Add    Action = "add"
	Remove Action = "remove"
)

type RegistryAdvice struct {
	Action  Action
	Backend Backend
}
