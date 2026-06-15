package pinaka

import "testing"

func TestConfig_RejectsEmptyAPIKey(t *testing.T) {
	c := Config{APIKey: "", Service: "svc"}
	if err := c.validate(); err == nil {
		t.Error("expected error for empty APIKey")
	}
}

func TestConfig_RejectsEmptyService(t *testing.T) {
	c := Config{APIKey: "pk_test", Service: ""}
	if err := c.validate(); err == nil {
		t.Error("expected error for empty Service")
	}
}

func TestConfig_DefaultsMaxLogLines(t *testing.T) {
	c := Config{APIKey: "pk_test", Service: "svc"}
	out := c.withDefaults()
	if out.MaxLogLines != 100 {
		t.Errorf("expected MaxLogLines=100, got %d", out.MaxLogLines)
	}
}

func TestConfig_CapsMaxLogLinesAt1000(t *testing.T) {
	c := Config{APIKey: "pk_test", Service: "svc", MaxLogLines: 5000}
	out := c.withDefaults()
	if out.MaxLogLines != 1000 {
		t.Errorf("expected MaxLogLines capped at 1000, got %d", out.MaxLogLines)
	}
}

func TestConfig_IsEnabledTrueWhenNil(t *testing.T) {
	c := Config{APIKey: "pk_test", Service: "svc"}
	out := c.withDefaults()
	if !out.isEnabled() {
		t.Error("expected isEnabled=true when Enabled is nil")
	}
}

func TestConfig_IsEnabledFalseWhenExplicitlyFalse(t *testing.T) {
	f := false
	c := Config{APIKey: "pk_test", Service: "svc", Enabled: &f}
	if c.isEnabled() {
		t.Error("expected isEnabled=false when Enabled is &false")
	}
}
