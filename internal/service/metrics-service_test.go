package service

import (
	"testing"

	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMetricsServiceSave(t *testing.T) {
	repo := new(mockmetricsRepository)
	counterMetric := models.Metrics{
		ID:    "first",
		MType: models.Counter,
		Delta: utils.GetIntPointer(10),
		Hash:  utils.CalculateHash("first", models.Counter),
	}
	repo.On("GetMetric", counterMetric).Return(&counterMetric)
	repo.On("SaveMetric", mock.Anything).Return()
	tests := []struct {
		name          string
		repo          metricsRepository
		metric        models.Metrics
		wantErr       bool
		expectedError error
	}{
		{
			name: "first",
			repo: repo,
			metric: models.Metrics{
				ID:    "first",
				MType: models.Counter,
				Delta: utils.GetIntPointer(10),
				Hash:  utils.CalculateHash("first", models.Counter),
			},
			wantErr: false,
		},
		{
			name: "second",
			repo: repo,
			metric: models.Metrics{
				ID:    "second",
				MType: models.Gauge,
				Value: utils.GetFloatPointer(10),
				Hash:  utils.CalculateHash("second", models.Gauge),
			},
			wantErr: false,
		},
		{
			name: "save bad request",
			repo: repo,
			metric: models.Metrics{
				ID:    "third",
				MType: "unexpectedType",
				Delta: utils.GetIntPointer(10),
				Hash:  utils.CalculateHash("third", models.Gauge),
			},
			wantErr:       true,
			expectedError: domain.ErrBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := New(tt.repo)
			gotErr := mc.Save(tt.metric)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Save() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				assert.Equal(t, tt.expectedError, gotErr)
			}
		})
	}
}
