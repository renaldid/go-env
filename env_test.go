package env_test

import (
	"testing"
	"time"

	"github.com/renaldid/go-env"
)

func TestGet_String(t *testing.T) {
	t.Setenv("GOENV_STR", "hello")
	if got := env.Get[string]("GOENV_STR", "default"); got != "hello" {
		t.Fatalf("got %q, want %q", got, "hello")
	}
}

func TestGet_String_NotSet(t *testing.T) {
	if got := env.Get[string]("GOENV_NOT_SET_XYZ", "default"); got != "default" {
		t.Fatalf("got %q, want %q", got, "default")
	}
}

func TestGet_Int(t *testing.T) {
	t.Setenv("GOENV_INT", "42")
	if got := env.Get[int]("GOENV_INT", 0); got != 42 {
		t.Fatalf("got %d, want %d", got, 42)
	}
}

func TestGet_Int_Invalid(t *testing.T) {
	t.Setenv("GOENV_INT_BAD", "abc")
	if got := env.Get[int]("GOENV_INT_BAD", 99); got != 99 {
		t.Fatalf("got %d, want %d", got, 99)
	}
}

func TestGet_Int64(t *testing.T) {
	t.Setenv("GOENV_INT64", "9999999999")
	if got := env.Get[int64]("GOENV_INT64", 0); got != 9999999999 {
		t.Fatalf("got %d, want %d", got, int64(9999999999))
	}
}

func TestGet_Int64_Invalid(t *testing.T) {
	t.Setenv("GOENV_INT64_BAD", "not_a_number")
	if got := env.Get[int64]("GOENV_INT64_BAD", 1); got != 1 {
		t.Fatalf("got %d, want %d", got, int64(1))
	}
}

func TestGet_Float64(t *testing.T) {
	t.Setenv("GOENV_FLOAT", "3.14")
	if got := env.Get[float64]("GOENV_FLOAT", 0); got != 3.14 {
		t.Fatalf("got %f, want %f", got, 3.14)
	}
}

func TestGet_Float64_Invalid(t *testing.T) {
	t.Setenv("GOENV_FLOAT_BAD", "not_float")
	if got := env.Get[float64]("GOENV_FLOAT_BAD", 1.5); got != 1.5 {
		t.Fatalf("got %f, want %f", got, 1.5)
	}
}

func TestGet_Bool_True(t *testing.T) {
	t.Setenv("GOENV_BOOL", "true")
	if got := env.Get[bool]("GOENV_BOOL", false); !got {
		t.Fatal("got false, want true")
	}
}

func TestGet_Bool_False(t *testing.T) {
	t.Setenv("GOENV_BOOL_F", "false")
	if got := env.Get[bool]("GOENV_BOOL_F", true); got {
		t.Fatal("got true, want false")
	}
}

func TestGet_Bool_Invalid(t *testing.T) {
	t.Setenv("GOENV_BOOL_BAD", "not_bool")
	if got := env.Get[bool]("GOENV_BOOL_BAD", true); !got {
		t.Fatal("got false, want true (default)")
	}
}

func TestGet_Duration(t *testing.T) {
	t.Setenv("GOENV_DUR", "5s")
	if got := env.Get[time.Duration]("GOENV_DUR", 0); got != 5*time.Second {
		t.Fatalf("got %v, want %v", got, 5*time.Second)
	}
}

func TestGet_Duration_Invalid(t *testing.T) {
	t.Setenv("GOENV_DUR_BAD", "not_duration")
	if got := env.Get[time.Duration]("GOENV_DUR_BAD", time.Minute); got != time.Minute {
		t.Fatalf("got %v, want %v", got, time.Minute)
	}
}

func TestMustGet_Success(t *testing.T) {
	t.Setenv("GOENV_MUST_INT", "7")
	if got := env.MustGet[int]("GOENV_MUST_INT"); got != 7 {
		t.Fatalf("got %d, want %d", got, 7)
	}
}

func TestMustGet_NotSet(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic, got none")
		}
	}()
	env.MustGet[string]("GOENV_MUST_NOT_SET_XYZ")
}

func TestMustGet_ParseError(t *testing.T) {
	t.Setenv("GOENV_MUST_BAD", "not_int")
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic, got none")
		}
	}()
	env.MustGet[int]("GOENV_MUST_BAD")
}
