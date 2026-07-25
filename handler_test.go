package pinaka

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pinaka-engineering/pinaka-go/capture"
	"github.com/pinaka-engineering/pinaka-go/transport"
)

func initTestSDK(t *testing.T, srv *httptest.Server) {
	t.Helper()
	transport.SetEndpoint(srv.URL)
	enabled := true
	Init(Config{APIKey: "pk_test", Service: "handler-test", Enabled: &enabled})
}

func TestHandler_AttachesRequestContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	initTestSDK(t, srv)

	var captured *capture.RequestContext
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = GetRequestContext(r)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/orders?id=123", nil)
	Handler(inner).ServeHTTP(httptest.NewRecorder(), req)

	if captured == nil {
		t.Fatal("expected request context to be attached")
	}
	if captured.Method != "GET" {
		t.Errorf("expected method GET, got %q", captured.Method)
	}
	if captured.Path != "/api/orders" {
		t.Errorf("expected path without query string, got %q", captured.Path)
	}
}

func TestHandler_RecoversPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	initTestSDK(t, srv)

	panicking := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("simulated panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/crash", nil)
	rr := httptest.NewRecorder()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic escaped Handler: %v", r)
		}
	}()

	Handler(panicking).ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 after panic, got %d", rr.Code)
	}
}

func TestHandler_StatusCodeCaptured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	initTestSDK(t, srv)

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rr := httptest.NewRecorder()
	Handler(inner).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rr.Code)
	}
}

func TestGetRequestContext_NilWhenNotWrapped(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/bare", nil)
	if GetRequestContext(req) != nil {
		t.Error("expected nil context for request not wrapped by Handler")
	}
}

func TestCaptureRequestError_DoesNotPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	initTestSDK(t, srv)

	req := httptest.NewRequest(http.MethodPost, "/pay", nil)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("CaptureRequestError panicked: %v", r)
		}
	}()
	CaptureRequestError(req, fmt.Errorf("payment failed"), true)
}
