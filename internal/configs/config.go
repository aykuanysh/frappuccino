package configs

import (
	"flag"
	"fmt"
	"os"
)

type ServerConfigs struct {
	Port string
}

type Config struct {
	ServerConfigs ServerConfigs
}

func NewConfig() *Config {
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	if *port == "" {
		fmt.Println("port is required")
		os.Exit(1)
	}

	return &Config{
		ServerConfigs: ServerConfigs{
			Port: *port,
		},
	}
}
