package handler

import models "github.com/kurokhtinIlya/go-metrics-service/internal/model"

type metricsService interface {
	Save(metric models.Metrics) error
}
