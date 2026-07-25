package pinaka

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/pinaka-engineering/pinaka-go/capture"
)

type contextKey struct{}

// Handler wraps a http.Handler, recovers panics, and attaches request context.
func Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rctx := &capture.RequestContext{
			Method: r.Method,
			Path:   capture.SanitizePath(r.URL.Path),
		}
		r = r.WithContext(context.WithValue(r.Context(), contextKey{}, rctx))

		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			if v := recover(); v != nil {
				rctx.StatusCode = http.StatusInternalServerError
				rctx.DurationMs = time.Since(start).Milliseconds()
				safeCapture(v, capture.ErrorOptions{
					Handled:    false,
					Request:    rctx,
					StackTrace: string(debug.Stack()),
				})
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(rw, r)

		rctx.StatusCode = rw.status
		rctx.DurationMs = time.Since(start).Milliseconds()
	})
}

// GetRequestContext retrieves the Pinaka request context stored by Handler.
func GetRequestContext(r *http.Request) *capture.RequestContext {
	v, _ := r.Context().Value(contextKey{}).(*capture.RequestContext)
	return v
}

// CaptureRequest is a convenience helper to capture an error with the current
// request context already extracted.
func CaptureRequestError(r *http.Request, err error, handled bool) {
	rctx := GetRequestContext(r)
	safeCapture(fmt.Errorf("%w", err), capture.ErrorOptions{
		Handled: handled,
		Request: rctx,
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
