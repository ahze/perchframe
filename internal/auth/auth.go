package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CookieName = "perchframe_admin"
	sessionTTL = 30 * 24 * time.Hour
	maxFails   = 5
	lockoutDur = 2 * time.Minute
)

var (
	ErrRateLimited = errors.New("too many failed attempts, try again in 2 minutes")
	ErrInvalidPIN  = errors.New("incorrect passcode")
)

type persisted struct {
	SigningKey string `json:"signing_key"`
	PinSalt    string `json:"pin_salt,omitempty"`
	PinHash    string `json:"pin_hash,omitempty"`
}

// Manager handles optional Admin PIN/passcode hashing, rate-limited verification, and HMAC session cookies.
type Manager struct {
	path   string
	envPIN string

	mu         sync.Mutex
	signingKey []byte
	pinSalt    string
	pinHash    string
	fails      int
	blockedTo  time.Time
}

// NewManager loads or initializes <dataDir>/auth.json.
func NewManager(dataDir, envPIN string) *Manager {
	m := &Manager{
		path:   filepath.Join(dataDir, "auth.json"),
		envPIN: strings.TrimSpace(envPIN),
	}
	if raw, err := os.ReadFile(m.path); err == nil {
		var p persisted
		if json.Unmarshal(raw, &p) == nil {
			if key, kerr := hex.DecodeString(p.SigningKey); kerr == nil && len(key) == 32 {
				m.signingKey = key
			}
			m.pinSalt = p.PinSalt
			m.pinHash = p.PinHash
		}
	}
	if len(m.signingKey) != 32 {
		m.signingKey = make([]byte, 32)
		_, _ = rand.Read(m.signingKey)
		_ = m.saveLocked()
	}
	return m
}

// Enabled reports whether an Admin PIN/passcode is configured (via UI or env).
func (m *Manager) Enabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pinHash != "" || m.envPIN != ""
}

// EnvManaged reports whether the PIN is supplied via environment variable.
func (m *Manager) EnvManaged() bool {
	return m.envPIN != ""
}

// SetPIN sets (or clears when empty) the persisted Admin PIN/passcode.
func (m *Manager) SetPIN(pin string) error {
	trimmed := strings.TrimSpace(pin)
	m.mu.Lock()
	defer m.mu.Unlock()
	if trimmed == "" {
		m.pinSalt = ""
		m.pinHash = ""
	} else {
		saltBytes := make([]byte, 16)
		_, _ = rand.Read(saltBytes)
		m.pinSalt = hex.EncodeToString(saltBytes)
		m.pinHash = hashPIN(m.pinSalt, trimmed)
	}
	m.fails = 0
	m.blockedTo = time.Time{}
	return m.saveLocked()
}

// Verify checks a candidate PIN against the configured hash or env PIN with brute-force lockout.
func (m *Manager) Verify(pin string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.pinHash == "" && m.envPIN == "" {
		return nil
	}
	if time.Now().Before(m.blockedTo) {
		return ErrRateLimited
	}
	trimmed := strings.TrimSpace(pin)
	ok := false
	if m.pinHash != "" {
		cand := hashPIN(m.pinSalt, trimmed)
		ok = subtle.ConstantTimeCompare([]byte(cand), []byte(m.pinHash)) == 1
	} else if m.envPIN != "" {
		ok = subtle.ConstantTimeCompare([]byte(trimmed), []byte(m.envPIN)) == 1
	}
	if ok {
		m.fails = 0
		m.blockedTo = time.Time{}
		return nil
	}
	m.fails++
	if m.fails >= maxFails {
		m.blockedTo = time.Now().Add(lockoutDur)
		m.fails = 0
		return ErrRateLimited
	}
	return ErrInvalidPIN
}

// IsAdminRequest reports whether the HTTP request is authorized for admin mutations.
// When no Admin PIN is configured, all requests are authorized (LAN-open default).
func (m *Manager) IsAdminRequest(r *http.Request) bool {
	if !m.Enabled() {
		return true
	}
	ck, err := r.Cookie(CookieName)
	if err != nil || ck.Value == "" {
		return false
	}
	return m.ValidateToken(ck.Value)
}

// IssueCookie sets an HttpOnly SameSite=Lax HMAC-signed admin session cookie.
func (m *Manager) IssueCookie(w http.ResponseWriter) {
	exp := time.Now().Add(sessionTTL).Unix()
	tok := m.signToken(exp)
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

// ClearCookie removes the admin session cookie.
func (m *Manager) ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// ValidateToken verifies an HMAC-signed token string and checks expiration.
func (m *Manager) ValidateToken(tok string) bool {
	parts := strings.Split(tok, ".")
	if len(parts) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	expected := m.signToken(exp)
	return subtle.ConstantTimeCompare([]byte(tok), []byte(expected)) == 1
}

func (m *Manager) signToken(exp int64) string {
	m.mu.Lock()
	key := append([]byte(nil), m.signingKey...)
	pinTag := m.pinHash
	if pinTag == "" {
		pinTag = m.envPIN
	}
	m.mu.Unlock()

	payload := strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(payload + "|" + pinTag))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

func (m *Manager) saveLocked() error {
	p := persisted{
		SigningKey: hex.EncodeToString(m.signingKey),
		PinSalt:    m.pinSalt,
		PinHash:    m.pinHash,
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(m.path), ".auth-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, m.path)
}

func hashPIN(salt, pin string) string {
	// Stretched SHA-256 (10,000 rounds) using pure stdlib.
	sum := sha256.Sum256([]byte(salt + ":" + pin))
	for i := 0; i < 10000; i++ {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}
