package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestCorruptAuthRestoresFromBackupOrFailsClosed(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir, "")
	if err := m.SetPIN("4321"); err != nil {
		t.Fatal(err)
	}
	// Second PIN update creates auth.json.bak holding PIN "4321".
	if err := m.SetPIN("8765"); err != nil {
		t.Fatal(err)
	}

	// Simulate torn 0-byte auth.json: should restore "4321" from .bak, never fail open!
	authPath := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(authPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	recovered := NewManager(dir, "")
	if !recovered.Enabled() || recovered.Corrupt() {
		t.Fatalf("expected auth restored from .bak, enabled=%v corrupt=%v", recovered.Enabled(), recovered.Corrupt())
	}
	if err := recovered.Verify("4321"); err != nil {
		t.Fatalf("expected restored .bak PIN 4321 to verify, got %v", err)
	}

	// Now corrupt BOTH auth.json and auth.json.bak: must fail CLOSED, never fail open!
	_ = os.WriteFile(authPath, []byte("{bad"), 0o600)
	_ = os.WriteFile(authPath+".bak", []byte("{bad"), 0o600)
	closed := NewManager(dir, "")
	if !closed.Enabled() || !closed.Corrupt() {
		t.Fatalf("expected fail-closed auth when both files corrupt: enabled=%v corrupt=%v", closed.Enabled(), closed.Corrupt())
	}
	req := httptest.NewRequest(http.MethodPost, "/api/settings", nil)
	if closed.IsAdminRequest(req) {
		t.Fatalf("expected admin request denied when auth is fail-closed")
	}
	if err := closed.Verify("4321"); !errors.Is(err, ErrCorruptAuth) {
		t.Fatalf("expected ErrCorruptAuth, got %v", err)
	}
}
