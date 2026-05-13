package env

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

var durationType = reflect.TypeOf(time.Duration(0))

// FieldError describes a validation or parsing failure for a single struct field.
type FieldError struct {
	Field string
	Key   string
	Msg   string
}

// Error implements the error interface.
func (e FieldError) Error() string {
	return fmt.Sprintf("%s (%s): %s", e.Key, e.Field, e.Msg)
}

// ValidationError is returned by [Bind] when one or more fields fail.
// All errors are collected before returning, so callers see every problem at once.
type ValidationError struct {
	Errors []FieldError
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	var sb strings.Builder
	sb.WriteString("env: validation failed:")
	for _, fe := range e.Errors {
		sb.WriteString("\n  ")
		sb.WriteString(fe.Error())
	}
	return sb.String()
}

type fieldSpec struct {
	name       string
	required   bool
	defVal     string
	hasDefault bool
	min        *float64
	max        *float64
	oneof      []string
	secret     bool
}

func parseTag(tag string) fieldSpec {
	parts := strings.Split(tag, ",")
	spec := fieldSpec{name: parts[0]}
	for _, opt := range parts[1:] {
		switch {
		case opt == "required":
			spec.required = true
		case opt == "secret":
			spec.secret = true
		case strings.HasPrefix(opt, "default="):
			spec.defVal = strings.TrimPrefix(opt, "default=")
			spec.hasDefault = true
		case strings.HasPrefix(opt, "min="):
			v, err := strconv.ParseFloat(strings.TrimPrefix(opt, "min="), 64)
			if err == nil {
				spec.min = &v
			}
		case strings.HasPrefix(opt, "max="):
			v, err := strconv.ParseFloat(strings.TrimPrefix(opt, "max="), 64)
			if err == nil {
				spec.max = &v
			}
		case strings.HasPrefix(opt, "oneof="):
			spec.oneof = strings.Fields(strings.TrimPrefix(opt, "oneof="))
		}
	}
	return spec
}

// Option configures the behavior of [Bind].
type Option func(*bindOptions)

type bindOptions struct {
	lookup func(string) (string, bool)
}

// WithLookup overrides the environment variable lookup function used by [Bind].
// The default is os.LookupEnv.
func WithLookup(fn func(string) (string, bool)) Option {
	return func(o *bindOptions) {
		o.lookup = fn
	}
}

// Bind populates a new T from environment variables described by env struct tags.
// All field errors are collected before returning, so callers see every problem at once.
func Bind[T any](opts ...Option) (*T, error) {
	o := &bindOptions{lookup: os.LookupEnv}
	for _, opt := range opts {
		opt(o)
	}

	var v T
	rv := reflect.ValueOf(&v).Elem()
	rt := rv.Type()

	if rt.Kind() != reflect.Struct {
		return nil, errors.New("env: Bind requires a struct type")
	}

	var errs []FieldError
	for i := 0; i < rt.NumField(); i++ {
		ft := rt.Field(i)
		fv := rv.Field(i)

		tag := ft.Tag.Get("env")
		if tag == "" || tag == "-" {
			continue
		}

		spec := parseTag(tag)

		raw, ok := o.lookup(spec.name)
		if !ok {
			if spec.hasDefault {
				raw = spec.defVal
			} else if spec.required {
				errs = append(errs, FieldError{Field: ft.Name, Key: spec.name, Msg: "required but not set"})
				continue
			} else {
				continue
			}
		}

		if err := setField(fv, raw, spec); err != nil {
			errs = append(errs, FieldError{Field: ft.Name, Key: spec.name, Msg: err.Error()})
		}
	}

	if len(errs) > 0 {
		return nil, &ValidationError{Errors: errs}
	}
	return &v, nil
}

func setField(fv reflect.Value, raw string, spec fieldSpec) error {
	if len(spec.oneof) > 0 {
		matched := false
		for _, v := range spec.oneof {
			if raw == v {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("must be one of [%s], got %q", strings.Join(spec.oneof, ", "), raw)
		}
	}

	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if fv.Type() == durationType {
			d, err := time.ParseDuration(raw)
			if err != nil {
				return fmt.Errorf("invalid duration %q", raw)
			}
			fv.SetInt(int64(d))
		} else {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid integer %q", raw)
			}
			if err := validateNumeric(float64(n), spec); err != nil {
				return err
			}
			fv.SetInt(n)
		}

	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return fmt.Errorf("invalid float %q", raw)
		}
		if err := validateNumeric(n, spec); err != nil {
			return err
		}
		fv.SetFloat(n)

	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid bool %q", raw)
		}
		fv.SetBool(b)

	default:
		return fmt.Errorf("unsupported field type %s", fv.Type())
	}
	return nil
}

func validateNumeric(val float64, spec fieldSpec) error {
	if spec.min != nil && val < *spec.min {
		return fmt.Errorf("value %v is below minimum %v", val, *spec.min)
	}
	if spec.max != nil && val > *spec.max {
		return fmt.Errorf("value %v is above maximum %v", val, *spec.max)
	}
	return nil
}
