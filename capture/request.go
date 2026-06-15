package capture

import "strings"

// RequestContext holds per-request metadata attached via context.
type RequestContext struct {
	Method     string
	Path       string
	StatusCode int
	DurationMs int64
}

// SanitizePath strips query parameters — never capture query values.
func SanitizePath(url string) string {
	if idx := strings.Index(url, "?"); idx != -1 {
		return url[:idx]
	}
	return url
}
