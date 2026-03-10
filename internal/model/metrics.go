package models

import (
	"bytes"
	"crypto/md5"
	"encoding/gob"
	"encoding/hex"

	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
	"github.com/kurokhtinIlya/go-metrics-service/pkg/utils"
)

const (
	Counter = "counter"
	Gauge   = "gauge"
)

// NOTE: Не усложняем пример, вводя иерархическую вложенность структур.
// Органичиваясь плоской моделью.
// Delta и Value объявлены через указатели,
// что бы отличать значение "0", от не заданного значения
// и соответственно не кодировать в структуру.
type Metrics struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}

func ToMetrics(id string, mType string, value string) (Metrics, error) {
	result := Metrics{}

	switch mType {
	case Counter:
		delta, err := utils.StringToInt(value)
		if err != nil {
			return result, domain.ErrBadRequest
		}
		result.Delta = &delta
	case Gauge:
		val, err := utils.StringToFloat(value)
		if err != nil {
			return result, domain.ErrBadRequest
		}
		result.Value = &val
	}

	result.ID = id
	result.MType = mType
	result.setHash()
	return result, nil
}

func (m *Metrics) setHash() {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	encoder.Encode(m.ID + m.MType)

	md5Hash := md5.Sum(buffer.Bytes())

	hexedMD5Hash := hex.EncodeToString(md5Hash[:])
	m.Hash = hexedMD5Hash
}
