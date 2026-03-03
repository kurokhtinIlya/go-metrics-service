package repository

type metricsRepository interface {
	SaveMetric() error
	GetMetric() error
}
