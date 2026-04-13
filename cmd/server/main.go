package main

import (
	"log"

	"green-api/infrastructure/config"
	"green-api/infrastructure/http/handler"
	"green-api/infrastructure/http/router"
	"green-api/internal/app/service"
)

func main() {
	cfg := config.Load()

	greenService := service.NewGreenAPIService()
	greenHandler := handler.NewGreenAPIHandler(greenService)
	r := router.New(greenHandler)

	log.Printf("server started at http://localhost%s", cfg.Addr)
	if err := r.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
