package capture

import "testing"

func TestSanitizePath_StripsQueryString(t *testing.T) {
	result := SanitizePath("/users/profile?id=123&token=secret")
	if result != "/users/profile" {
		t.Errorf("expected %q, got %q", "/users/profile", result)
	}
}

func TestSanitizePath_LeavesCleanPathUnchanged(t *testing.T) {
	result := SanitizePath("/api/v1/orders")
	if result != "/api/v1/orders" {
		t.Errorf("expected %q, got %q", "/api/v1/orders", result)
	}
}

func TestSanitizePath_HandlesEmptyString(t *testing.T) {
	result := SanitizePath("")
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestSanitizePath_HandlesRootWithQuery(t *testing.T) {
	result := SanitizePath("/?debug=true")
	if result != "/" {
		t.Errorf("expected %q, got %q", "/", result)
	}
}
