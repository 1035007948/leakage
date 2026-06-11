package utils

import (
	"fmt"
	"strconv"
)

func ToInt(v string, defaultVal int) int {
	if v == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return i
}

func ToFloat(v string, defaultVal float64) float64 {
	if v == "" {
		return defaultVal
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return defaultVal
	}
	return f
}

func Required(value, fieldName string) error {
	if value == "" {
		return fmt.Errorf("%s 不能为空", fieldName)
	}
	return nil
}
