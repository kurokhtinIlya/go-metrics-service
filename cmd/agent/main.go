package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kurokhtinIlya/go-metrics-service/internal/agent"
	"github.com/kurokhtinIlya/go-metrics-service/internal/config"
	pkgConfig "github.com/kurokhtinIlya/go-metrics-service/pkg/config"
)

const (
	agentConfigName = "agent"
)

type configuration struct {
	Agent  config.Agent
	Server config.Server
}

func main() {
	var conf configuration
	err := pkgConfig.ReadConfig(&conf, agentConfigName, pkgConfig.AutomaticEnvConfigurer)
	if err != nil {
		log.Panic("Error while reading the config")
	}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	agentClient := agent.New(conf.Agent, conf.Server)
	log.Print("Client is started")
	<-quit

	agentClient.Close()
}
