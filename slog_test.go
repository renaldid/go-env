package env_test

import (
	"log/slog"
	"testing"

	"github.com/renaldid/go-env"
)

type logConfig struct {
	Host   string `env:"HOST"`
	Secret string `env:"SECRET,secret"`
	Noenv  string
	Skip   string `env:"-"`
}

func TestLogValue_Pointer(t *testing.T) {
	cfg := &logConfig{Host: "localhost", Secret: "s3cr3t"}
	v := env.LogValue(cfg)
	if v.Kind() != slog.KindGroup {
		t.Fatalf("kind: got %v, want Group", v.Kind())
	}
	attrs := v.Group()
	if len(attrs) != 2 {
		t.Fatalf("attrs count: got %d, want 2", len(attrs))
	}
	if attrs[0].Key != "HOST" || attrs[0].Value.String() != "localhost" {
		t.Errorf("HOST attr: got key=%q value=%q", attrs[0].Key, attrs[0].Value.String())
	}
	if attrs[1].Key != "SECRET" || attrs[1].Value.String() != "***" {
		t.Errorf("SECRET attr: got key=%q value=%q", attrs[1].Key, attrs[1].Value.String())
	}
}

func TestLogValue_Struct(t *testing.T) {
	cfg := logConfig{Host: "example.com"}
	v := env.LogValue(cfg)
	if v.Kind() != slog.KindGroup {
		t.Fatalf("kind: got %v, want Group", v.Kind())
	}
}

func TestLogValue_Nil(t *testing.T) {
	v := env.LogValue(nil)
	if v.Kind() != slog.KindAny {
		t.Fatalf("kind: got %v, want Any", v.Kind())
	}
}

func TestLogValue_NilPointer(t *testing.T) {
	var cfg *logConfig
	v := env.LogValue(cfg)
	if v.Kind() != slog.KindAny {
		t.Fatalf("kind: got %v, want Any", v.Kind())
	}
}

func TestLogValue_NonStruct(t *testing.T) {
	v := env.LogValue("just a string")
	if v.Kind() == slog.KindGroup {
		t.Fatal("expected non-group kind for non-struct input")
	}
}
