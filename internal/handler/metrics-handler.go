package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/kurokhtinIlya/go-metrics-service/internal/config"
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
)

type metricsHandler struct {
	service metricsService
	config  config.Server
}

func New(service metricsService, config config.Server) metricsHandler {
	return metricsHandler{
		service: service,
		config:  config,
	}
}

func (mh *metricsHandler) Handle() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/update/{type}/{ID}/{value}", mh.update)
	return http.ListenAndServe(":"+strconv.Itoa(mh.config.Port), mux)
}

func (mh *metricsHandler) update(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		returnError(res, domain.ErrMethodNotAllowed)
	}
	mType := req.PathValue("type")
	ID := req.PathValue("ID")
	value := req.PathValue("value")

	res.Header().Add("Content-Type", "text/plain")
	metric, err := models.ToMetrics(ID, mType, value)
	if err != nil {
		returnError(res, err)
		return
	}

	err = mh.service.Save(metric)
	if err != nil {
		returnError(res, err)
		return
	} else {
		res.WriteHeader(http.StatusOK)
	}
	_, _ = res.Write([]byte("{}"))
}

func returnError(res http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrBadRequest) {
		res.WriteHeader(http.StatusBadRequest)
	} else if errors.Is(err, domain.ErrNotFound) {
		res.WriteHeader(http.StatusNotFound)
	} else if errors.Is(err, domain.ErrMethodNotAllowed) {
		res.WriteHeader(http.StatusMethodNotAllowed)
	} else {
		res.WriteHeader(http.StatusInternalServerError)
	}
	_, _ = res.Write([]byte("{}"))
}
