package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Targets    []string `json:"targets"`
	Port       string   `json:"port"`
	MaxTokens  int      `json:"max_tokens"`
	RefillRate int      `json:"refill_rate"`
}

func LoadConfig() Config {
	file, err := os.Open("config.json")
	if err != nil {
		// Fallback for when running directly inside cmd/gateway directory
		file, err = os.Open("../../config.json")
		if err != nil {
			panic("Cannot open config.json")
		}
	}
	defer file.Close()

	var con Config
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&con)
	if err != nil {
		panic("Error parsing config.json")
	}
	// Debug: Print to see what was parsed
	fmt.Printf("[Config] Loaded Config: %+v\n", con)
	return con
}
