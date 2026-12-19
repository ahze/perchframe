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
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/store"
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
	ErrCorruptAuth = errors.New("passcode file (auth.json) is damaged; set PERCHFRAME_ADMIN_PIN or remove auth.json to reset")
)

type persisted struct {
	Schema     int    `json:"schema,omitempty"`
	SigningKey string `json:"signing_key"`
	PinSalt    string `json:"pin_salt,omitempty"`
	PinHash    string `json:"pin_hash,omitempty"`
}

var knownAuthKeys = store.KnownJSONKeys(persisted{})

// Manager handles optional Admin passcode hashing, rate-limited verification, and HMAC session cookies.
type Manager struct {
	path   string
	envPIN string

	mu         sync.Mutex
	signingKey []byte
	pinSalt    string
	pinHash    string
	corrupt    bool
	warning    string
	extra      map[string]json.RawMessage
	fails      int
	blockedTo  time.Time
}

// NewManager loads or initializes <dataDir>/auth.json, failing closed if auth.json is corrupt
// with no valid backup and no PERCHFRAME_ADMIN_PIN override.
func NewManager(dataDir, envPIN string) *Manager {
	m := &Manager{
		path:   filepath.Join(dataDir, "auth.json"),
		envPIN: strings.TrimSpace(envPIN),
	}
	var p persisted
	res, err := store.ReadJSON(m.path, &p, 0o600)
	if res.Warning != "" {
		m.warning = res.Warning
	}
	switch res.Source {
	case store.SourceMissing:
		m.signingKey = make([]byte, 32)
		_, _ = rand.Read(m.signingKey)
		_ = m.saveLocked()
	case store.SourcePrimary, store.SourceBackup:
		m.extra = store.ExtractExtra(res.RawMap, knownAuthKeys)
		m.pinSalt = p.PinSalt
		m.pinHash = p.PinHash
		if key, kerr := hex.DecodeString(p.SigningKey); kerr == nil && len(key) == 32 {
			m.signingKey = key
		} else {
			m.signingKey = make([]byte, 32)
			_, _ = rand.Read(m.signingKey)
			_ = m.saveLocked()
		}
	default:
		// Corrupt primary AND no valid .bak: fail closed instead of silently clearing the passcode!
		_ = err
		m.signingKey = make([]byte, 32)
		_, _ = rand.Read(m.signingKey)
		if m.envPIN == "" {
			m.corrupt = true
		}
	}
	return m
}

// Enabled reports whether an Admin passcode is configured (or locked fail-closed due to corruption).
func (m *Manager) Enabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.corrupt || m.pinHash != "" || m.envPIN != ""
}

// Corrupt reports whether auth.json failed to parse with no valid backup and no env override.
func (m *Manager) Corrupt() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.corrupt
}

// Warning returns any startup recovery or corruption message for diagnostics/UI.
func (m *Manager) Warning() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.warning
}

// EnvManaged reports whether the passcode is supplied via environment variable.
func (m *Manager) EnvManaged() bool {
	return m.envPIN != ""
}

// SetPIN sets (or clears when empty) the persisted Admin passcode.
func (m *Manager) SetPIN(pin string) error {
	trimmed := strings.TrimSpace(pin)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.corrupt && m.envPIN == "" {
		return ErrCorruptAuth
	}
	if trimmed == "" {
		m.pinSalt = ""
		m.pinHash = ""
	} else {
		saltBytes := make([]byte, 16)
		_, _ = rand.Read(saltBytes)
		m.pinSalt = hex.EncodeToString(saltBytes)
		m.pinHash = hashPIN(m.pinSalt, trimmed)
	}
	m.corrupt = false
	m.fails = 0
	m.blockedTo = time.Time{}
	return m.saveLocked()
}

// Verify checks a candidate passcode against the configured hash or env passcode with brute-force lockout.
func (m *Manager) Verify(pin string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.corrupt && m.envPIN == "" {
		return ErrCorruptAuth
	}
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
// When no Admin passcode is configured (and auth.json is healthy), all requests are authorized.
func (m *Manager) IsAdminRequest(r *http.Request) bool {
	if !m.Enabled() {
		return true
	}
	if m.Corrupt() && m.envPIN == "" {
		return false
	}
	ck, err := r.Cookie(CookieName)
	if err != nil || ck.Value == "" {
		return false
	}
	return m.ValidateToken(ck.Value)
}

// IssueCookie sets an HttpOnly SameSite=Lax HMAC-signed admin session cookie.
func (m *Manager) IssueCookie(w http.ResponseWriter) {
	m.IssueCookieForRequest(w, nil)
}

// IssueCookieForRequest sets the session cookie, marking Secure=true when served over HTTPS.
func (m *Manager) IssueCookieForRequest(w http.ResponseWriter, r *http.Request) {
	exp := time.Now().Add(sessionTTL).Unix()
	tok := m.signToken(exp)
	secure := false
	if r != nil {
		if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
			secure = true
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

// ClearCookie removes the admin session cookie.
func (m *Manager) ClearCookie(w http.ResponseWriter) {
	m.ClearCookieForRequest(w, nil)
}

// ClearCookieForRequest removes the admin session cookie, matching Secure=true over HTTPS.
func (m *Manager) ClearCookieForRequest(w http.ResponseWriter, r *http.Request) {
	secure := false
	if r != nil {
		if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
			secure = true
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// ValidateToken verifies an HMAC-signed token string and checks expiration.
func (m *Manager) ValidateToken(tok string) bool {
	if m.Corrupt() && m.envPIN == "" {
		return false
	}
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
		Schema:     store.CurrentSchema,
		SigningKey: hex.EncodeToString(m.signingKey),
		PinSalt:    m.pinSalt,
		PinHash:    m.pinHash,
	}
	raw, err := store.MarshalWithSchemaAndExtra(store.CurrentSchema, p, m.extra)
	if err != nil {
		return err
	}
	return store.WriteAtomic(m.path, raw, 0o600)
}

func hashPIN(salt, pin string) string {
	// Stretched SHA-256 (10,000 rounds) using pure stdlib.
	sum := sha256.Sum256([]byte(salt + ":" + pin))
	for i := 0; i < 10000; i++ {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}
