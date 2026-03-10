package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"runtime"
	"time"

	"github.com/kurokhtinIlya/go-metrics-service/internal/config"
	models "github.com/kurokhtinIlya/go-metrics-service/internal/model"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/utils"
)

type agentClient struct {
	serverHost         string
	client             *http.Client
	hardcodedStatsList map[string]string
	memCache           map[string]models.Metrics
	cancelFn           context.CancelFunc
	config             config.Agent
}

const (
	update                 = "/update/"
	delimeter              = "/"
	hardcodedStatsListFile = "./resources/metrics.json"
	randomValue            = "RandomValue"
	pollCount              = "PollCount"
)

func New(config config.Agent, serverConfig config.Server) agentClient {
	var hardcodedStatsList map[string]string
	statsList, err := os.Open(hardcodedStatsListFile)
	if err != nil {
		log.Panic("File reading error")
	} else {
		defer statsList.Close()

		byteValue, _ := io.ReadAll(statsList)

		err = json.Unmarshal(byteValue, &hardcodedStatsList)
		if err != nil {
			log.Panic("File parsing error")
		}
	}

	flusherCtx, cancel := context.WithCancel(context.Background())
	agentClient := agentClient{
		serverHost:         serverConfig.URL,
		client:             &http.Client{},
		hardcodedStatsList: hardcodedStatsList,
		memCache:           make(map[string]models.Metrics, len(hardcodedStatsList)),
		cancelFn:           cancel,
		config:             config,
	}

	go func() {
	outer:
		for {
			select {
			case <-time.Tick(config.SendMetricsTimer):
				agentClient.initialSend()
			case <-flusherCtx.Done():
				break outer
			}
		}
	}()

	go func() {
	outer:
		for {
			select {
			case <-time.Tick(config.UpdateMetricsTimer):
				agentClient.updateMemStats()
			case <-flusherCtx.Done():
				break outer
			}
		}
	}()

	return agentClient
}

func (ac *agentClient) updateMemStats() {
	log.Print("Update metrics")
	pollMetric, err := models.ToMetrics(pollCount, models.Counter, "0")
	if err != nil {
		log.Printf("Error when creating metric %s with val 0", pollCount)
	}
	for key, mType := range ac.hardcodedStatsList {
		if key == pollCount {
			continue
		}
		if key == randomValue {
			val := utils.FloatToString(rand.Float64())
			metric, err := models.ToMetrics(randomValue, models.Gauge, val)
			if err != nil {
				log.Printf("Error when creating metric %s with val %s", key, val)
			}
			ac.memCache[metric.Hash] = metric
		} else {
			val := utils.ReflectToFloat(getMetric(key))
			strVal := utils.FloatToString(val)
			metric, err := models.ToMetrics(key, mType, strVal)
			if err != nil {
				log.Printf("Error when creating metric %s with val %s", key, strVal)
			}
			ac.memCache[metric.Hash] = metric
		}
		delta := *pollMetric.Delta + 1
		pollMetric.Delta = &delta
	}
	ac.memCache[pollMetric.Hash] = pollMetric
}

func (ac *agentClient) initialSend() {
	log.Print("Send metrics")
	for _, metric := range ac.memCache {
		ac.send(metric)
	}
}

func (ac *agentClient) send(metric models.Metrics) {
	endpoint, err := ac.createPath(metric)
	if err != nil {
		log.Printf("Error when sending metrics type: %s, id: %s", metric.MType, metric.ID)
	}
	request, err := http.NewRequest(http.MethodPost, endpoint, nil)
	if err != nil {
		log.Printf("Error when sending metrics type: %s, id: %s", metric.MType, metric.ID)
	}

	request.Header.Set("Content-Type", "text/plain")

	response, err := ac.client.Do(request)
	if err != nil {
		log.Printf("Error when sending metrics type: %s, id: %s", metric.MType, metric.ID)
	}

	if response == nil || response.StatusCode != http.StatusOK {
		log.Printf("Error when sending metrics type: %s, id: %s", metric.MType, metric.ID)
	}
	if response != nil {
		response.Body.Close()
	}
}

func (ac *agentClient) createPath(metric models.Metrics) (string, error) {
	value := ""
	if metric.MType == models.Counter {
		value = fmt.Sprintf("%d", *metric.Delta)
	} else {
		value = fmt.Sprintf("%f", *metric.Value)
	}
	return url.JoinPath(ac.serverHost, update, metric.MType, delimeter, metric.ID, delimeter, value)
}

func getMetric(name string) reflect.Value {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	objVal := reflect.ValueOf(&memStats)
	result := reflect.Indirect(objVal).FieldByName(name)
	return result
}

func (ac *agentClient) Close() {
	log.Print("Stopping agent client")
	ac.cancelFn()
}
