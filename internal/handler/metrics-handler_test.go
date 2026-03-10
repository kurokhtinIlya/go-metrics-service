package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kurokhtinIlya/go-metrics-service/internal/config"
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricsHandlerUpdate(t *testing.T) {
	counterWithError := models.Metrics{
		ID:    "counterWithError",
		MType: models.Counter,
		Value: utils.GetFloatPointer(10),
		Hash:  utils.CalculateHash("counterWithError", models.Counter),
	}
	server := config.Server{
		URL:  "http://localhost:8080",
		Port: 8080,
	}
	type want struct {
		code        int
		response    string
		contentType string
	}
	tests := []struct {
		name    string
		service metricsService
		metric  models.Metrics
		want    want
		wantErr bool
	}{
		{
			name: "positive test #1",
			metric: models.Metrics{
				ID:    "first",
				MType: models.Counter,
				Delta: utils.GetIntPointer(10),
				Hash:  utils.CalculateHash("first", models.Counter),
			},
			want: want{
				code:        200,
				response:    `{}`,
				contentType: "text/plain",
			},
			wantErr: false,
		},
		{
			name: "positive test #2",
			metric: models.Metrics{
				ID:    "second",
				MType: models.Gauge,
				Value: utils.GetFloatPointer(10),
				Hash:  utils.CalculateHash("second", models.Gauge),
			},
			want: want{
				code:        200,
				response:    `{}`,
				contentType: "text/plain",
			},
			wantErr: false,
		},
		{
			name:   "error test #1",
			metric: counterWithError,
			want: want{
				code:        400,
				response:    `{}`,
				contentType: "text/plain",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		service := new(mockmetricsService)
		if tt.wantErr {
			createMocks(service, tt.metric, domain.ErrBadRequest)
		} else {
			createMocks(service, tt.metric, nil)
		}
		mh := New(service, server)
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/update", nil)
			request.SetPathValue("ID", tt.metric.ID)
			request.SetPathValue("type", tt.metric.MType)
			if tt.metric.Delta != nil {
				request.SetPathValue("value", utils.IntToString(*tt.metric.Delta))
			} else {
				request.SetPathValue("value", utils.FloatToString(*tt.metric.Value))
			}
			request.Header.Set("Content-Type", "text/plain")

			w := httptest.NewRecorder()
			mh.update(w, request)

			res := w.Result()

			assert.Equal(t, tt.want.code, res.StatusCode)

			defer res.Body.Close()
			resBody, err := io.ReadAll(res.Body)

			require.NoError(t, err)
			assert.JSONEq(t, tt.want.response, string(resBody))
			assert.Equal(t, tt.want.contentType, res.Header.Get("Content-Type"))
		})
	}
}

func createMocks(service *mockmetricsService, metric models.Metrics, error error) {
	if error != nil {
		service.On("Save", metric).Return(error)
	} else {
		service.On("Save", metric).Return(nil)
	}
}
