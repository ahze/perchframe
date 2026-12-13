package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManagerPINAndCookie(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir, "")
	if m.Enabled() {
		t.Fatalf("expected auth disabled by default")
	}

	if err := m.SetPIN("2468"); err != nil {
		t.Fatalf("SetPIN failed: %v", err)
	}
	if !m.Enabled() {
		t.Fatalf("expected auth enabled after SetPIN")
	}

	// Reload from disk and verify persistence.
	m2 := NewManager(dir, "")
	if !m2.Enabled() {
		t.Fatalf("expected auth enabled after reload")
	}
	if err := m2.Verify("9999"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("expected ErrInvalidPIN, got %v", err)
	}
	if err := m2.Verify("2468"); err != nil {
		t.Fatalf("expected valid PIN to succeed, got %v", err)
	}

	rec := httptest.NewRecorder()
	m2.IssueCookie(rec)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}

	req := httptest.NewRequest(http.MethodPost, "/api/settings", nil)
	if m2.IsAdminRequest(req) {
		t.Fatalf("expected unauthenticated request to be rejected")
	}
	req.AddCookie(cookies[0])
	if !m2.IsAdminRequest(req) {
		t.Fatalf("expected signed cookie request to be authorized")
	}

	// Changing the PIN should immediately invalidate old sessions.
	if err := m2.SetPIN("1357"); err != nil {
		t.Fatalf("SetPIN change failed: %v", err)
	}
	if m2.IsAdminRequest(req) {
		t.Fatalf("expected old cookie to be invalidated after PIN change")
	}
}
