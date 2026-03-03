package service

import (
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
)

type metricsRepository interface {
	SaveMetric(metric models.Metrics)
	GetMetric(metric models.Metrics) *models.Metrics
}
