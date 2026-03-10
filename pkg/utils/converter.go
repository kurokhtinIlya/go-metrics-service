package utils

import (
	"bytes"
	"crypto/md5"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"

	"github.com/kurokhtinIlya/go-metrics-service/pkg/domain"
)

func FloatToString(value float64) string {
	return fmt.Sprintf("%f", value)
}

func StringToFloat(value string) (float64, error) {
	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, domain.ErrBadRequest
	}
	return result, nil
}

func ReflectToFloat(value reflect.Value) float64 {
	if val, ok := value.Interface().(float64); ok {
		return val
	}
	if val := ReflectToInt(value); val != nil {
		return float64(*val)
	} else if val := ReflectToUInt64(value); val != nil {
		return float64(*val)
	} else {
		val := ReflectToUInt32(value)
		return float64(*val)
	}
}

func IntToString(value int64) string {
	return fmt.Sprintf("%d", value)
}

func StringToInt(value string) (int64, error) {
	result, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, domain.ErrBadRequest
	}
	return result, nil
}

func ReflectToInt(value reflect.Value) *int64 {
	if val, ok := value.Interface().(int64); ok {
		return &val
	}
	return nil
}

func ReflectToUInt64(value reflect.Value) *uint64 {
	if val, ok := value.Interface().(uint64); ok {
		return &val
	}
	return nil
}

func ReflectToUInt32(value reflect.Value) *uint32 {
	if val, ok := value.Interface().(uint32); ok {
		return &val
	}
	return nil
}

func GetFloatPointer(val int64) *float64 {
	result := float64(val)
	return &result
}

func GetIntPointer(val int64) *int64 {
	return &val
}

func CalculateHash(id, mType string) string {
	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	encoder.Encode(id + mType)

	md5Hash := md5.Sum(buffer.Bytes())

	hexedMD5Hash := hex.EncodeToString(md5Hash[:])
	return hexedMD5Hash
}
