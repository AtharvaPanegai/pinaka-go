// Package pinaka provides automatic error capture and runtime context
// for Go applications, enabling AI-powered root cause analysis via Pinaka.
package pinaka

import (
	"fmt"
	"os"
	"time"

	"github.com/pinaka-engineering/pinaka-go/capture"
	"github.com/pinaka-engineering/pinaka-go/transport"
)

const sdkVersion = "0.1.0"

var cfg Config

// Init initializes the SDK. Call this once at application startup.
// defer Flush() to ensure any buffered events are sent on shutdown.
func Init(c Config) {
	if err := c.validate(); err != nil {
		fmt.Fprintf(os.Stderr, "[Pinaka] Initialization failed: %v\n", err)
		return
	}
	cfg = c.withDefaults()
	capture.InitBuffer(cfg.MaxLogLines)
	if cfg.Debug {
		fmt.Printf("[Pinaka] Initialized — service: %s, env: %s\n", cfg.Service, cfg.Environment)
	}
}

// Flush blocks until any in-flight events complete (best-effort, 5s timeout).
// Intended for use with defer in main().
func Flush() {
	time.Sleep(100 * time.Millisecond) // give goroutines a chance to finish
}

// CaptureError captures an error with optional context.
func CaptureError(err interface{}, opts capture.ErrorOptions) {
	safeCapture(err, opts)
}

// PinakaWriter implements io.Writer for integration with any Go logger.
// Usage with slog:
//
//	logger := slog.New(slog.NewTextHandler(
//	    io.MultiWriter(os.Stdout, &pinaka.PinakaWriter{}), nil,
//	))
type PinakaWriter = capture.PinakaWriter

// ── internal ──────────────────────────────────────────────────────────────────

func safeCapture(v interface{}, opts capture.ErrorOptions) {
	defer func() {
		if r := recover(); r != nil && cfg.Debug {
			fmt.Printf("[Pinaka] SDK internal error: %v\n", r)
		}
	}()

	if !cfg.isEnabled() {
		return
	}

	normalized := capture.NormalizeError(v, opts)
	payload := buildPayload(normalized, opts)
	transport.Send(payload, cfg.Debug)
}

type pinakaPayload struct {
	APIKey      string       `json:"apiKey"`
	Service     string       `json:"service"`
	RepoId      string       `json:"repoId,omitempty"`
	Environment string       `json:"environment"`
	Language    string       `json:"language"`
	SDKVersion  string       `json:"sdkVersion"`
	Error       errorBlock   `json:"error"`
	Context     contextBlock `json:"context"`
}

type errorBlock struct {
	Message    string `json:"message"`
	Type       string `json:"type"`
	StackTrace string `json:"stackTrace"`
	Handled    bool   `json:"handled"`
}

type contextBlock struct {
	Request        *requestBlock `json:"request,omitempty"`
	RecentLogs     []string      `json:"recentLogs"`
	CommitSha      string        `json:"commitSha,omitempty"`
	ServiceName    string        `json:"serviceName"`
	ServiceVersion string        `json:"serviceVersion,omitempty"`
	Hostname       string        `json:"hostname"`
	Timestamp      string        `json:"timestamp"`
}

type requestBlock struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	StatusCode int    `json:"statusCode,omitempty"`
	DurationMs int64  `json:"durationMs,omitempty"`
}

func buildPayload(err capture.CapturedError, opts capture.ErrorOptions) pinakaPayload {
	hostname, _ := os.Hostname()
	commitSha := os.Getenv("GIT_COMMIT")
	if commitSha == "" {
		commitSha = os.Getenv("COMMIT_SHA")
	}

	p := pinakaPayload{
		APIKey:      cfg.APIKey,
		Service:     cfg.Service,
		RepoId:      cfg.RepoId,
		Environment: cfg.Environment,
		Language:    "go",
		SDKVersion:  sdkVersion,
		Error: errorBlock{
			Message:    err.Message,
			Type:       err.Type,
			StackTrace: err.StackTrace,
			Handled:    err.Handled,
		},
		Context: contextBlock{
			RecentLogs:     capture.GetRecentLogs(),
			CommitSha:      commitSha,
			ServiceName:    cfg.Service,
			ServiceVersion: cfg.Release,
			Hostname:       hostname,
			Timestamp:      time.Now().UTC().Format(time.RFC3339Nano),
		},
	}

	if opts.Request != nil {
		p.Context.Request = &requestBlock{
			Method:     opts.Request.Method,
			Path:       opts.Request.Path,
			StatusCode: opts.Request.StatusCode,
			DurationMs: opts.Request.DurationMs,
		}
	}

	return p
}
