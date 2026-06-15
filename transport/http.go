package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var pinakaAPI = "https://api.getpinaka.com/v1/ingest"

// SetEndpoint overrides the ingest endpoint. Intended for tests only.
func SetEndpoint(url string) { pinakaAPI = url }

// Send dispatches the payload in a goroutine — never blocks the caller.
func Send(payload interface{}, debug bool) {
	go func() {
		if err := sendWithRetry(payload, debug); err != nil && debug {
			fmt.Printf("[Pinaka] Failed to send event: %v\n", err)
		}
	}()
}

func sendWithRetry(payload interface{}, debug bool) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, pinakaAPI, bytes.NewReader(body))
		if err != nil {
			cancel()
			return fmt.Errorf("new request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		cancel()

		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		resp.Body.Close()

		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusAccepted {
			return nil
		}
		if resp.StatusCode == http.StatusUnauthorized {
			if debug {
				fmt.Println("[Pinaka] Invalid API key — check your dashboard at getpinaka.com")
			}
			return nil // never retry auth failures
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			time.Sleep(time.Duration(attempt*2) * time.Second)
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		// 4xx other than 401/429 — don't retry
		return nil
	}

	return lastErr
}
