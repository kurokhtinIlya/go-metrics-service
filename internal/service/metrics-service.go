package service

import (
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
)

type metricsService struct {
	repo metricsRepository
}

func New(repo metricsRepository) metricsService {
	return metricsService{
		repo: repo,
	}
}

func (mc *metricsService) Save(metric models.Metrics) error {
	if metric.MType == "" {
		return domain.ErrNotFound
	}
	switch metric.MType {
	case models.Gauge:
		mc.repo.SaveMetric(metric)
	case models.Counter:
		mc.saveCounter(&metric, mc.repo.GetMetric(metric))
	default:
		return domain.ErrBadRequest
	}
	return nil
}

func (mc *metricsService) saveCounter(newMetric *models.Metrics, oldMetric *models.Metrics) {
	if newMetric == nil {
		return
	}
	if oldMetric != nil {
		delta := *oldMetric.Delta + *newMetric.Delta
		newMetric.Delta = &delta
	}
	mc.repo.SaveMetric(*newMetric)
}
