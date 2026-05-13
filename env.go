package env

import (
	"os"
	"strconv"
	"time"
)

// Scalar is the set of types supported by [Get] and [MustGet].
type Scalar interface {
	string | int | int64 | float64 | bool | time.Duration
}

// Get returns the value of the environment variable key parsed as T,
// or defaultVal if the variable is not set or cannot be parsed.
func Get[T Scalar](key string, defaultVal T) T {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return defaultVal
	}
	v, err := parseScalar[T](raw)
	if err != nil {
		return defaultVal
	}
	return v
}

// MustGet returns the value of the environment variable key parsed as T.
// It panics if the variable is not set or cannot be parsed.
func MustGet[T Scalar](key string) T {
	raw, ok := os.LookupEnv(key)
	if !ok {
		panic("env: " + key + " is not set")
	}
	v, err := parseScalar[T](raw)
	if err != nil {
		panic("env: " + key + ": " + err.Error())
	}
	return v
}

func parseScalar[T Scalar](raw string) (T, error) {
	var zero T
	switch p := any(&zero).(type) {
	case *string:
		*p = raw
	case *int:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return zero, err
		}
		*p = int(n)
	case *int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return zero, err
		}
		*p = n
	case *float64:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return zero, err
		}
		*p = f
	case *bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return zero, err
		}
		*p = b
	case *time.Duration:
		d, err := time.ParseDuration(raw)
		if err != nil {
			return zero, err
		}
		*p = d
	}
	return zero, nil
}
