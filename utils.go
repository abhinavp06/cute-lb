package main

import (
	"log"
	"os"
)

func ReadYaml(osReadFilePath string) []byte {
	data, err := os.ReadFile(osReadFilePath)
	if err != nil {
		log.Fatalf("error reading backend config file: %v", err)
	}

    return data
}
