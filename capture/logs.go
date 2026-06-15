package capture

import (
	"strings"
	"sync"
	"time"
)

var (
	mu       sync.Mutex
	buffer   []string
	maxLines = 100
)

// PinakaWriter implements io.Writer so it integrates with any Go logger.
type PinakaWriter struct{}

func (w *PinakaWriter) Write(p []byte) (int, error) {
	AddToBuffer(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

// InitBuffer sets the maximum number of log lines retained.
func InitBuffer(max int) {
	mu.Lock()
	defer mu.Unlock()
	maxLines = max
	buffer = make([]string, 0, max)
}

// AddToBuffer appends a log line with an ISO timestamp prefix.
func AddToBuffer(line string) {
	mu.Lock()
	defer mu.Unlock()
	entry := time.Now().UTC().Format(time.RFC3339) + " " + line
	buffer = append(buffer, entry)
	if len(buffer) > maxLines {
		buffer = buffer[1:]
	}
}

// GetRecentLogs returns a snapshot of the current buffer.
func GetRecentLogs() []string {
	mu.Lock()
	defer mu.Unlock()
	out := make([]string, len(buffer))
	copy(out, buffer)
	return out
}

// ClearBuffer resets the buffer (used in tests).
func ClearBuffer() {
	mu.Lock()
	defer mu.Unlock()
	buffer = buffer[:0]
}
