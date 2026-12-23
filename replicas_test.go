package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// With POET_SECRET two replicas accept each other's image links; without it each process has a
// key of its own, and a link from another one is refused.
func TestReplicasShareMediaLinks(t *testing.T) {
	status := func(secret string) int {
		t.Helper()
		a, _, _, is := testServer(t)
		b, _, _, _ := testServer(t)
		a.key, b.key = mediaKey([]byte(secret)), mediaKey([]byte(secret))
		if bytes.Equal(a.key, b.key) != (secret != "") {
			t.Fatal("wrong keys")
		}
		rec := httptest.NewRecorder()
		b.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, a.proxy(is.URL+"/a.png"), nil))
		return rec.Code
	}
	if got := status(strings.Repeat("s", 32)); got == http.StatusForbidden {
		t.Error("a link from the other replica was refused")
	}
	if got := status(""); got != http.StatusForbidden {
		t.Errorf("random keys: %d, want 403", got)
	}
}

func TestSecretTooShort(t *testing.T) {
	t.Setenv("POET_INSTANCE", "https://example.social")
	t.Setenv("POET_BASE_URL", "https://destaque.example.social")
	t.Setenv("POET_SECRET", "short-value")
	if _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "POET_SECRET") || strings.Contains(err.Error(), "short-value") {
		t.Errorf("got %v", err)
	}
	t.Setenv("POET_SECRET", strings.Repeat("s", 32))
	if _, err := loadConfig(); err != nil {
		t.Error(err)
	}
}
