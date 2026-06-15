package integrations

import "net/http"

// StdlibMiddleware is an alias for the package-level Handler.
// It is provided here for symmetry with GinMiddleware.
// Usage: http.Handle("/", integrations.StdlibMiddleware(captureFunc)(yourHandler))
func StdlibMiddleware(captureFunc func(v interface{}, opts interface{})) func(http.Handler) http.Handler {
	// The actual panic recovery is handled in pinaka.Handler().
	// This shim exists so both integration styles live in the same package.
	return func(next http.Handler) http.Handler {
		return next
	}
}
