package config

import "time"

type Agent struct {
	Port               int           `json:"port" default:"8081"`
	UpdateMetricsTimer time.Duration `json:"update-metrics-timer" default:"2s"`
	SendMetricsTimer   time.Duration `json:"send-metrics-timer" default:"10s"`
}

type Server struct {
	Url  string `json:"url" default:"http://localhost:8080"`
	Port int    `json:"port" default:"8080"`
}
