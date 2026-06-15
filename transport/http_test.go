package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSend_PostsToEndpoint(t *testing.T) {
	var received []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	SetEndpoint(srv.URL)
	Send(map[string]string{"apiKey": "pk_test", "service": "go-test"}, false)
	time.Sleep(100 * time.Millisecond)

	if len(received) == 0 {
		t.Fatal("expected request body, got nothing")
	}
	var payload map[string]string
	if err := json.Unmarshal(received, &payload); err != nil {
		t.Fatalf("response was not valid JSON: %v", err)
	}
	if payload["service"] != "go-test" {
		t.Errorf("expected service=go-test, got %q", payload["service"])
	}
}

func TestSend_NoRetryOn401(t *testing.T) {
	var callCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	SetEndpoint(srv.URL)
	Send(map[string]string{"apiKey": "bad"}, false)
	time.Sleep(100 * time.Millisecond)

	if atomic.LoadInt32(&callCount) != 1 {
		t.Errorf("expected exactly 1 call on 401, got %d", callCount)
	}
}

func TestSend_RetriesOnServerError(t *testing.T) {
	var callCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	SetEndpoint(srv.URL)
	Send(map[string]string{}, false)
	time.Sleep(5 * time.Second) // allow all 3 retry backoffs

	if atomic.LoadInt32(&callCount) != 3 {
		t.Errorf("expected 3 attempts on 500, got %d", callCount)
	}
}

func TestSend_ReturnsImmediately(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond) // slow server
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	SetEndpoint(srv.URL)
	start := time.Now()
	Send(map[string]string{}, false)
	elapsed := time.Since(start)

	if elapsed > 50*time.Millisecond {
		t.Errorf("Send() blocked for %v — expected fire-and-forget", elapsed)
	}
}

func TestSend_SilentOnNetworkFailure(t *testing.T) {
	SetEndpoint("http://127.0.0.1:1") // nothing listening here
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Send() panicked: %v", r)
		}
	}()
	Send(map[string]string{}, false)
	time.Sleep(3 * time.Second)
}
