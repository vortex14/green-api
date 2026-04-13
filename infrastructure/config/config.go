package config

import "os"

type AppConfig struct {
	Addr string
}

func Load() AppConfig {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	return AppConfig{Addr: addr}
}
