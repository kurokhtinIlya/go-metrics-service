package repository

import (
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
)

type metricsRepo struct {
	memStorage map[string]models.Metrics
}

func New() metricsRepo {
	return metricsRepo{
		memStorage: make(map[string]models.Metrics, 0),
	}
}

func (m *metricsRepo) SaveMetric(metric models.Metrics) {
	m.memStorage[metric.Hash] = metric
}

func (m *metricsRepo) GetMetric(metric models.Metrics) *models.Metrics {
	if val, ok := m.memStorage[metric.Hash]; ok {
		return &val
	}
	return nil
}
