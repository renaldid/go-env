package env_test

import (
	"strings"
	"testing"
	"time"

	"github.com/renaldid/go-env"
)

func lookup(m map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := m[key]
		return v, ok
	}
}

type fullConfig struct {
	Host    string        `env:"HOST,required"`
	Port    int           `env:"PORT,default=8080,min=1,max=65535"`
	Debug   bool          `env:"DEBUG,default=true"`
	Rate    float64       `env:"RATE,default=1.0"`
	Timeout time.Duration `env:"TIMEOUT,default=30s"`
	Secret  string        `env:"SECRET_KEY,secret"`
	AppEnv  string        `env:"APP_ENV,default=production,oneof=dev staging production"`
	Ignored string
	Skipped string `env:"-"`
}

func TestBind_Success(t *testing.T) {
	cfg, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST":       "localhost",
		"PORT":       "9090",
		"DEBUG":      "false",
		"RATE":       "2.5",
		"TIMEOUT":    "1m",
		"SECRET_KEY": "s3cr3t",
		"APP_ENV":    "dev",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "localhost" {
		t.Errorf("Host: got %q, want %q", cfg.Host, "localhost")
	}
	if cfg.Port != 9090 {
		t.Errorf("Port: got %d, want %d", cfg.Port, 9090)
	}
	if cfg.Debug {
		t.Error("Debug: want false")
	}
	if cfg.Rate != 2.5 {
		t.Errorf("Rate: got %v, want 2.5", cfg.Rate)
	}
	if cfg.Timeout != time.Minute {
		t.Errorf("Timeout: got %v, want 1m", cfg.Timeout)
	}
	if cfg.Secret != "s3cr3t" {
		t.Errorf("Secret: got %q, want %q", cfg.Secret, "s3cr3t")
	}
	if cfg.AppEnv != "dev" {
		t.Errorf("AppEnv: got %q, want %q", cfg.AppEnv, "dev")
	}
	if cfg.Ignored != "" {
		t.Error("Ignored should be zero value")
	}
	if cfg.Skipped != "" {
		t.Error("Skipped should be zero value")
	}
}

func TestBind_Defaults(t *testing.T) {
	cfg, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST": "localhost",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port default: got %d, want 8080", cfg.Port)
	}
	if !cfg.Debug {
		t.Error("Debug default: want true")
	}
	if cfg.Rate != 1.0 {
		t.Errorf("Rate default: got %v, want 1.0", cfg.Rate)
	}
	if cfg.Timeout != 30*time.Second {
		t.Errorf("Timeout default: got %v, want 30s", cfg.Timeout)
	}
	if cfg.AppEnv != "production" {
		t.Errorf("AppEnv default: got %q, want %q", cfg.AppEnv, "production")
	}
}

func TestBind_Required_Missing(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{})))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "HOST") {
		t.Errorf("error should mention HOST, got: %v", err)
	}
}

func TestBind_InvalidInt(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST": "localhost",
		"PORT": "abc",
	})))
	if err == nil {
		t.Fatal("expected error for invalid PORT")
	}
}

func TestBind_InvalidFloat(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST": "localhost",
		"RATE": "not_float",
	})))
	if err == nil {
		t.Fatal("expected error for invalid RATE")
	}
}

func TestBind_InvalidBool(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST":  "localhost",
		"DEBUG": "not_bool",
	})))
	if err == nil {
		t.Fatal("expected error for invalid DEBUG")
	}
}

func TestBind_InvalidDuration(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST":    "localhost",
		"TIMEOUT": "not_duration",
	})))
	if err == nil {
		t.Fatal("expected error for invalid TIMEOUT")
	}
}

func TestBind_BelowMin(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST": "localhost",
		"PORT": "0",
	})))
	if err == nil {
		t.Fatal("expected error for PORT below minimum")
	}
}

func TestBind_AboveMax(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST": "localhost",
		"PORT": "99999",
	})))
	if err == nil {
		t.Fatal("expected error for PORT above maximum")
	}
}

func TestBind_Oneof_Invalid(t *testing.T) {
	_, err := env.Bind[fullConfig](env.WithLookup(lookup(map[string]string{
		"HOST":    "localhost",
		"APP_ENV": "invalid",
	})))
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV")
	}
}

type multiRequired struct {
	A string `env:"MULTI_A,required"`
	B string `env:"MULTI_B,required"`
	C string `env:"MULTI_C,required"`
}

func TestBind_MultipleErrors(t *testing.T) {
	_, err := env.Bind[multiRequired](env.WithLookup(lookup(map[string]string{})))
	ve, ok := err.(*env.ValidationError)
	if !ok {
		t.Fatalf("expected *env.ValidationError, got %T", err)
	}
	if len(ve.Errors) != 3 {
		t.Errorf("expected 3 errors, got %d", len(ve.Errors))
	}
	if !strings.HasPrefix(ve.Error(), "env: validation failed:") {
		t.Errorf("unexpected error string: %s", ve.Error())
	}
}

func TestBind_FieldError_String(t *testing.T) {
	fe := env.FieldError{Field: "Host", Key: "HOST", Msg: "required but not set"}
	want := "HOST (Host): required but not set"
	if got := fe.Error(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBind_NonStruct(t *testing.T) {
	_, err := env.Bind[string]()
	if err == nil {
		t.Fatal("expected error for non-struct type")
	}
}

type unsupportedConfig struct {
	Tags []string `env:"TAGS"`
}

func TestBind_UnsupportedType(t *testing.T) {
	_, err := env.Bind[unsupportedConfig](env.WithLookup(lookup(map[string]string{
		"TAGS": "a,b,c",
	})))
	if err == nil {
		t.Fatal("expected error for unsupported field type")
	}
}

type invalidMinMaxConfig struct {
	Port int `env:"PORT,min=abc,max=xyz"`
}

func TestBind_InvalidTagMinMax(t *testing.T) {
	cfg, err := env.Bind[invalidMinMaxConfig](env.WithLookup(lookup(map[string]string{
		"PORT": "8080",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port: got %d, want 8080", cfg.Port)
	}
}

type intVariantsConfig struct {
	A int8  `env:"INT8_A"`
	B int16 `env:"INT16_B"`
	C int32 `env:"INT32_C"`
}

func TestBind_IntVariants(t *testing.T) {
	cfg, err := env.Bind[intVariantsConfig](env.WithLookup(lookup(map[string]string{
		"INT8_A":  "127",
		"INT16_B": "32767",
		"INT32_C": "2147483647",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.A != 127 {
		t.Errorf("A: got %d, want 127", cfg.A)
	}
	if cfg.B != 32767 {
		t.Errorf("B: got %d, want 32767", cfg.B)
	}
	if cfg.C != 2147483647 {
		t.Errorf("C: got %d, want 2147483647", cfg.C)
	}
}

type float32Config struct {
	Rate float32 `env:"FLOAT32_RATE"`
}

func TestBind_Float32(t *testing.T) {
	cfg, err := env.Bind[float32Config](env.WithLookup(lookup(map[string]string{
		"FLOAT32_RATE": "3.14",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Rate < 3.13 || cfg.Rate > 3.15 {
		t.Errorf("Rate: got %v, want ~3.14", cfg.Rate)
	}
}

type floatBoundedConfig struct {
	Rate float64 `env:"BOUNDED_RATE,min=0.0,max=10.0"`
}

func TestBind_FloatAboveMax(t *testing.T) {
	_, err := env.Bind[floatBoundedConfig](env.WithLookup(lookup(map[string]string{
		"BOUNDED_RATE": "15.0",
	})))
	if err == nil {
		t.Fatal("expected error for float above maximum")
	}
}
