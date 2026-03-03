package handler

import (
	"errors"
	"net/http"

	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
)

type metricsHandler struct {
	service metricsService
}

func New(service metricsService) metricsHandler {
	return metricsHandler{
		service: service,
	}
}

func (mh *metricsHandler) Handle() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/update/{type}/{ID}/{value}", mh.update)
	return http.ListenAndServe(`:8080`, mux)
}

func (mh *metricsHandler) update(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		returnError(res, models.ErrMethodNotAllowed)
	}
	mType := req.PathValue("type")
	ID := req.PathValue("ID")
	value := req.PathValue("value")

	metric, err := models.ToMetrics(ID, mType, value)
	if err != nil {
		returnError(res, err)
	}

	err = mh.service.Save(metric)
	if err != nil {
		returnError(res, err)
	} else {
		res.WriteHeader(http.StatusOK)
	}
	_, _ = res.Write([]byte(""))
}

func returnError(res http.ResponseWriter, err error) {
	if errors.Is(err, models.ErrBadRequest) {
		res.WriteHeader(http.StatusBadRequest)
	} else if errors.Is(err, models.ErrNotFound) {
		res.WriteHeader(http.StatusNotFound)
	} else if errors.Is(err, models.ErrMethodNotAllowed) {
		res.WriteHeader(http.StatusMethodNotAllowed)
	} else {
		res.WriteHeader(http.StatusInternalServerError)
	}
	_, _ = res.Write([]byte(""))
}
