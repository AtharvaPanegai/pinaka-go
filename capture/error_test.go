package capture

import (
	"errors"
	"testing"
)

func TestNormalizeError_FromErrorType(t *testing.T) {
	err := errors.New("something went wrong")
	result := NormalizeError(err, ErrorOptions{Handled: true})

	if result.Message != "something went wrong" {
		t.Errorf("expected message %q, got %q", "something went wrong", result.Message)
	}
	if result.Type != "*errors.errorString" {
		t.Errorf("unexpected type %q", result.Type)
	}
	if result.StackTrace == "" {
		t.Error("expected non-empty stack trace")
	}
}

func TestNormalizeError_FromString(t *testing.T) {
	result := NormalizeError("plain string error", ErrorOptions{})

	if result.Message != "plain string error" {
		t.Errorf("expected message %q, got %q", "plain string error", result.Message)
	}
}

func TestNormalizeError_FromArbitraryValue(t *testing.T) {
	result := NormalizeError(42, ErrorOptions{})

	if result.Message == "" {
		t.Error("expected non-empty message for arbitrary value")
	}
}

func TestNormalizeError_HandledFlagPreserved(t *testing.T) {
	handled := NormalizeError(errors.New("e"), ErrorOptions{Handled: true})
	unhandled := NormalizeError(errors.New("e"), ErrorOptions{Handled: false})

	if !handled.Handled {
		t.Error("expected handled=true")
	}
	if unhandled.Handled {
		t.Error("expected handled=false")
	}
}

func TestNormalizeError_CustomStackTracePreferred(t *testing.T) {
	custom := "custom stack trace line 1\nline 2"
	result := NormalizeError(errors.New("e"), ErrorOptions{StackTrace: custom})

	if result.StackTrace != custom {
		t.Errorf("expected custom stack trace, got %q", result.StackTrace)
	}
}
