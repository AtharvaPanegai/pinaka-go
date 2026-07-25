package pinaka

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pinaka-engineering/pinaka-go/capture"
	"github.com/pinaka-engineering/pinaka-go/transport"
)

func newTestServer(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(srv.Close)
	return srv, &count
}

func TestInit_RejectsInvalidConfig(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Init panicked on invalid config: %v", r)
		}
	}()
	Init(Config{APIKey: "", Service: ""})
}

func TestCaptureError_SendsPayload(t *testing.T) {
	srv, count := newTestServer(t)
	transport.SetEndpoint(srv.URL)

	enabled := true
	Init(Config{APIKey: "pk_test", Service: "pinaka-test", Enabled: &enabled})
	CaptureError(errors.New("test error"), capture.ErrorOptions{Handled: true})
	time.Sleep(100 * time.Millisecond)

	if atomic.LoadInt32(count) == 0 {
		t.Error("expected at least one ingest call")
	}
}

func TestCaptureError_SkipsWhenDisabled(t *testing.T) {
	srv, count := newTestServer(t)
	transport.SetEndpoint(srv.URL)

	disabled := false
	Init(Config{APIKey: "pk_test", Service: "disabled-test", Enabled: &disabled})
	CaptureError(errors.New("should be ignored"), capture.ErrorOptions{Handled: true})
	time.Sleep(100 * time.Millisecond)

	if atomic.LoadInt32(count) != 0 {
		t.Error("expected no ingest call when SDK is disabled")
	}
}

func TestCaptureError_NeverPanics(t *testing.T) {
	transport.SetEndpoint("http://127.0.0.1:1") // unreachable — tests silent failure
	enabled := true
	Init(Config{APIKey: "pk_test", Service: "panic-test", Enabled: &enabled})

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("CaptureError panicked: %v", r)
		}
	}()
	CaptureError(nil, capture.ErrorOptions{})
	CaptureError("string error", capture.ErrorOptions{Handled: false})
	CaptureError(42, capture.ErrorOptions{Handled: false})
}
