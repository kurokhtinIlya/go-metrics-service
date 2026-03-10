package repository

import (
	"testing"

	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestSaveAndGetMetric(t *testing.T) {
	tests := []struct {
		name       string
		metric     models.Metrics
		whantError error
	}{
		{
			name: "save gauge",
			metric: models.Metrics{
				ID:    "first",
				MType: models.Gauge,
				Value: utils.GetFloatPointer(10),
				Hash:  utils.CalculateHash("first", models.Gauge),
			},
			whantError: nil,
		},
		{
			name: "save counter",
			metric: models.Metrics{
				ID:    "second",
				MType: models.Counter,
				Delta: utils.GetIntPointer(10),
				Hash:  utils.CalculateHash("second", models.Counter),
			},
			whantError: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New()
			m.SaveMetric(tt.metric)
			saved := m.GetMetric(tt.metric)
			assert.Equal(t, saved, &tt.metric)
		})
	}
}
