package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kurokhtinIlya/go-metrics-service/internal/config"
	"github.com/kurokhtinIlya/go-metrics-service/internal/handler"
	"github.com/kurokhtinIlya/go-metrics-service/internal/repository"
	"github.com/kurokhtinIlya/go-metrics-service/internal/service"
	pkgConfig "github.com/kurokhtinIlya/go-metrics-service/pkg/config"
)

const (
	serverConfigName = "server"
)

type configuration struct {
	Server config.Server
}

func main() {
	var conf configuration
	err := pkgConfig.ReadConfig(&conf, serverConfigName, pkgConfig.AutomaticEnvConfigurer)
	if err != nil {
		log.Panic("Error while reading the config")
	}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	metricsRepository := repository.New()
	metricsService := service.New(&metricsRepository)
	metricsHandler := handler.New(&metricsService, conf.Server)

	go metricsHandler.Handle()
	log.Print("Server is started")
	<-quit
}
