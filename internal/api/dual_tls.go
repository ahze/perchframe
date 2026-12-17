package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/store"
)

// WrapDualTLSListener multiplexes plain HTTP and self-signed HTTPS on the same
// TCP listener by peeking the first byte of each accepted connection (0x16 =
// TLS ClientHello handshake). That lets LAN users open https://<host>:8082/flash/
// to satisfy Chromium's Secure Context requirement for WebUSB without breaking
// existing http://<host>:8082 clients or requiring a second firewall port.
func WrapDualTLSListener(inner net.Listener, dataDir string) (net.Listener, error) {
	tlsCfg, err := buildLocalTLSConfig(dataDir)
	if err != nil {
		return nil, err
	}
	dl := &dualTLSListener{
		Listener: inner,
		tlsCfg:   tlsCfg,
		conns:    make(chan net.Conn, 64),
		errCh:    make(chan error, 1),
		closed:   make(chan struct{}),
	}
	go dl.acceptLoop()
	return dl, nil
}

type dualTLSListener struct {
	net.Listener
	tlsCfg    *tls.Config
	conns     chan net.Conn
	errCh     chan error
	closed    chan struct{}
	closeOnce sync.Once
}

func (l *dualTLSListener) acceptLoop() {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			select {
			case l.errCh <- err:
			default:
			}
			return
		}
		go l.classifyConn(c)
	}
}

func (l *dualTLSListener) classifyConn(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	var first [1]byte
	n, err := c.Read(first[:])
	_ = c.SetReadDeadline(time.Time{})
	if n == 0 {
		if err != nil && !errors.Is(err, io.EOF) {
			_ = c.Close()
			return
		}
		_ = c.Close()
		return
	}
	pc := &prefixConn{Conn: c, first: first[0], hasFirst: true}
	var out net.Conn = pc
	// TLS Record Layer ContentType 0x16 = Handshake (ClientHello)
	if first[0] == 0x16 {
		out = tls.Server(pc, l.tlsCfg)
	}
	select {
	case l.conns <- out:
	case <-l.closed:
		_ = out.Close()
	}
}

func (l *dualTLSListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case err := <-l.errCh:
		return nil, err
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *dualTLSListener) Close() error {
	var err error
	l.closeOnce.Do(func() {
		close(l.closed)
		err = l.Listener.Close()
	})
	return err
}

type prefixConn struct {
	net.Conn
	mu       sync.Mutex
	first    byte
	hasFirst bool
}

func (p *prefixConn) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	p.mu.Lock()
	if p.hasFirst {
		b[0] = p.first
		p.hasFirst = false
		p.mu.Unlock()
		return 1, nil
	}
	p.mu.Unlock()
	return p.Conn.Read(b)
}

func buildLocalTLSConfig(dataDir string) (*tls.Config, error) {
	baseCert, privKey, err := loadOrCreateBaseKey(dataDir)
	if err != nil {
		return nil, err
	}
	var certsDir string
	if strings.TrimSpace(dataDir) != "" {
		certsDir = filepath.Join(dataDir, "tls-certs")
		_ = os.MkdirAll(certsDir, 0o700)
	}
	const maxSNICache = 64
	var (
		cacheMu    sync.Mutex
		cache      = make(map[string]*tls.Certificate, maxSNICache)
		cacheOrder = make([]string, 0, maxSNICache)
	)
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"h2", "http/1.1"},
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			sni := strings.ToLower(strings.TrimSpace(hello.ServerName))
			if sni == "" || len(sni) > 253 || !isSafeHostHeader(sni) {
				return baseCert, nil
			}
			cacheMu.Lock()
			if cert, ok := cache[sni]; ok {
				cacheMu.Unlock()
				return cert, nil
			}
			cacheMu.Unlock()
			cert, err := loadOrSignHostCert(certsDir, privKey, sni)
			if err != nil {
				return baseCert, nil
			}
			cacheMu.Lock()
			if len(cache) >= maxSNICache {
				evict := cacheOrder[0]
				cacheOrder = cacheOrder[1:]
				delete(cache, evict)
			}
			cache[sni] = cert
			cacheOrder = append(cacheOrder, sni)
			cacheMu.Unlock()
			return cert, nil
		},
	}, nil
}

func sanitizeCertFilename(host string) string {
	if host == "" {
		return "_default"
	}
	var b strings.Builder
	for _, r := range strings.ToLower(host) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), ".")
	if out == "" {
		return "_default"
	}
	if len(out) > 120 {
		out = out[:120]
	}
	return out
}

func loadPersistedCert(certPath string, priv *ecdsa.PrivateKey) *tls.Certificate {
	if certPath == "" || priv == nil {
		return nil
	}
	raw, err := os.ReadFile(certPath)
	if err != nil {
		return nil
	}
	blk, _ := pem.Decode(raw)
	if blk == nil || blk.Type != "CERTIFICATE" {
		return nil
	}
	leaf, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return nil
	}
	// Reuse persisted cert only if it matches priv and has at least 30 days remaining.
	pub, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || !pub.Equal(&priv.PublicKey) {
		return nil
	}
	if time.Now().Add(30 * 24 * time.Hour).After(leaf.NotAfter) {
		return nil
	}
	return &tls.Certificate{
		Certificate: [][]byte{blk.Bytes},
		PrivateKey:  priv,
		Leaf:        leaf,
	}
}

func loadOrSignHostCert(certsDir string, priv *ecdsa.PrivateKey, extraHost string) (*tls.Certificate, error) {
	var certPath string
	if certsDir != "" {
		certPath = filepath.Join(certsDir, sanitizeCertFilename(extraHost)+".pem")
		if existing := loadPersistedCert(certPath, priv); existing != nil {
			return existing, nil
		}
	}
	cert, err := signHostCert(priv, extraHost)
	if err != nil {
		return nil, err
	}
	if certPath != "" && len(cert.Certificate) > 0 {
		pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
		_ = store.WriteAtomic(certPath, pemBytes, 0o600)
	}
	return cert, nil
}

func loadOrCreateBaseKey(dataDir string) (*tls.Certificate, *ecdsa.PrivateKey, error) {
	var keyPath, certsDir string
	if strings.TrimSpace(dataDir) != "" {
		_ = os.MkdirAll(dataDir, 0o755)
		keyPath = filepath.Join(dataDir, "tls-local-key.pem")
		certsDir = filepath.Join(dataDir, "tls-certs")
		_ = os.MkdirAll(certsDir, 0o700)
		if raw, err := os.ReadFile(keyPath); err == nil {
			if blk, _ := pem.Decode(raw); blk != nil {
				if k, err := x509.ParseECPrivateKey(blk.Bytes); err == nil {
					cert, err := loadOrSignHostCert(certsDir, k, "")
					if err == nil {
						return cert, k, nil
					}
				}
			}
		}
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	if keyPath != "" {
		if der, err := x509.MarshalECPrivateKey(priv); err == nil {
			pemBytes := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
			_ = store.WriteAtomic(keyPath, pemBytes, 0o600)
		}
	}
	cert, err := loadOrSignHostCert(certsDir, priv, "")
	if err != nil {
		return nil, nil, err
	}
	return cert, priv, nil
}

func signHostCert(priv *ecdsa.PrivateKey, extraHost string) (*tls.Certificate, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	dnsSet := map[string]bool{"localhost": true, "perchframe.local": true, "perchframe.lan": true}
	ipList := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	ipSeen := map[string]bool{"127.0.0.1": true, "::1": true}

	if hn, err := os.Hostname(); err == nil && hn != "" {
		short := strings.Split(strings.ToLower(hn), ".")[0]
		dnsSet[strings.ToLower(hn)] = true
		if short != "" {
			dnsSet[short] = true
			dnsSet[short+".lan"] = true
			dnsSet[short+".local"] = true
		}
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP != nil {
				s := ipnet.IP.String()
				if !ipSeen[s] {
					ipSeen[s] = true
					ipList = append(ipList, ipnet.IP)
				}
			}
		}
	}
	if extraHost != "" {
		if ip := net.ParseIP(extraHost); ip != nil {
			s := ip.String()
			if !ipSeen[s] {
				ipList = append(ipList, ip)
			}
		} else {
			dnsSet[extraHost] = true
		}
	}
	dnsNames := make([]string, 0, len(dnsSet))
	for d := range dnsSet {
		dnsNames = append(dnsNames, d)
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization: []string{"PerchFrame Local WebUSB"},
			CommonName:   "PerchFrame Local HTTPS",
		},
		NotBefore:             now.Add(-1 * time.Hour),
		NotAfter:              now.Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipList,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  priv,
	}, nil
}
