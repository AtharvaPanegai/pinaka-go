package capture

import (
	"strings"
	"sync"
	"testing"
)

func resetBuffer(max int) {
	InitBuffer(max)
	ClearBuffer()
}

func TestAddToBuffer_AppendsEntry(t *testing.T) {
	resetBuffer(100)
	AddToBuffer("INFO test message")
	logs := GetRecentLogs()
	if len(logs) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(logs))
	}
	if !strings.Contains(logs[0], "test message") {
		t.Errorf("log entry missing message: %q", logs[0])
	}
}

func TestAddToBuffer_IncludesTimestamp(t *testing.T) {
	resetBuffer(100)
	AddToBuffer("INFO timestamped")
	logs := GetRecentLogs()
	// ISO 8601 prefix: 2026-...
	if len(logs) == 0 || !strings.HasPrefix(logs[0], "20") {
		t.Errorf("expected ISO timestamp prefix, got %q", logs[0])
	}
}

func TestBuffer_CircularEviction(t *testing.T) {
	resetBuffer(3)
	for i := 0; i < 5; i++ {
		AddToBuffer("line")
	}
	logs := GetRecentLogs()
	if len(logs) != 3 {
		t.Errorf("expected 3 entries after eviction, got %d", len(logs))
	}
}

func TestGetRecentLogs_ReturnsCopy(t *testing.T) {
	resetBuffer(100)
	AddToBuffer("original")
	logs := GetRecentLogs()
	logs = append(logs, "injected")

	fresh := GetRecentLogs()
	if len(fresh) != 1 {
		t.Errorf("buffer was mutated externally — expected 1 entry, got %d", len(fresh))
	}
}

func TestClearBuffer_EmptiesBuffer(t *testing.T) {
	resetBuffer(100)
	AddToBuffer("will be cleared")
	ClearBuffer()
	if len(GetRecentLogs()) != 0 {
		t.Error("expected empty buffer after ClearBuffer()")
	}
}

func TestAddToBuffer_ConcurrentWritesSafe(t *testing.T) {
	resetBuffer(1000)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			AddToBuffer("concurrent line")
		}(i)
	}
	wg.Wait()
	logs := GetRecentLogs()
	if len(logs) == 0 {
		t.Error("expected log entries after concurrent writes")
	}
}
