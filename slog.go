package env

import (
	"log/slog"
	"reflect"
)

// LogValue returns a slog.Value representing the env-tagged fields of v.
// Fields tagged with "secret" are replaced with "***".
// v must be a struct or a pointer to a struct; other values are returned as-is.
func LogValue(v any) slog.Value {
	if v == nil {
		return slog.AnyValue(nil)
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return slog.AnyValue(nil)
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return slog.AnyValue(v)
	}
	rt := rv.Type()
	var attrs []slog.Attr
	for i := 0; i < rt.NumField(); i++ {
		ft := rt.Field(i)
		fv := rv.Field(i)
		tag := ft.Tag.Get("env")
		if tag == "" || tag == "-" {
			continue
		}
		spec := parseTag(tag)
		if spec.secret {
			attrs = append(attrs, slog.String(spec.name, "***"))
		} else {
			attrs = append(attrs, slog.Any(spec.name, fv.Interface()))
		}
	}
	return slog.GroupValue(attrs...)
}
