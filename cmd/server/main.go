package main

import (
	"log"
	"os"

	"github.com/kurokhtinIlya/go-metrics-service/internal/handler"
	"github.com/kurokhtinIlya/go-metrics-service/internal/repository"
	"github.com/kurokhtinIlya/go-metrics-service/internal/service"
)

func main() {
	quit := make(chan os.Signal, 1)
	metricsRepository := repository.New()
	metricsService := service.New(&metricsRepository)
	metricsHandler := handler.New(&metricsService)

	go metricsHandler.Handle()
	log.Print("Server is started")
	<-quit
}
