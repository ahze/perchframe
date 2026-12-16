package mdns

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	mdnsAddr    = "224.0.0.251:5353"
	serviceType = "_perchframe._tcp.local."
	typeA       = 1
	typePTR     = 12
	typeTXT     = 16
	typeSRV     = 33
	typeANY     = 255
	classIN     = 1
	classFlush  = 0x8001
)

// Advertiser broadcasts _perchframe._tcp.local. over IPv4 mDNS so Android NsdManager
// discovers PerchFrame automatically without requiring Avahi or mDNSResponder.
type Advertiser struct {
	instance string
	host     string
	port     uint16
	txt      []string
}

// NewAdvertiser constructs an mDNS advertiser from a listen address (e.g. ":8082") and display title.
func NewAdvertiser(listenAddr, title string) *Advertiser {
	return NewAdvertiserWithVersion(listenAddr, title, "0.1.0")
}

// NewAdvertiserWithVersion constructs an mDNS advertiser with an explicit daemon version string.
func NewAdvertiserWithVersion(listenAddr, title, version string) *Advertiser {
	_, portStr, err := net.SplitHostPort(listenAddr)
	port := uint16(8082)
	if err == nil {
		if p, perr := strconv.Atoi(portStr); perr == nil && p > 0 && p <= 65535 {
			port = uint16(p)
		}
	}
	hostname, _ := os.Hostname()
	hostname = strings.Split(strings.TrimSpace(hostname), ".")[0]
	if hostname == "" {
		hostname = "perchframe"
	}
	inst := strings.ReplaceAll(strings.TrimSpace(title), ".", "-")
	if inst == "" {
		inst = "PerchFrame"
	}
	ver := strings.TrimSpace(version)
	if ver == "" {
		ver = "0.1.0"
	}
	return &Advertiser{
		instance: inst,
		host:     hostname + ".local.",
		port:     port,
		txt:      []string{"app=perchframe", "version=" + ver, "title=" + inst},
	}
}

// Run starts listening for IPv4 mDNS queries on all active non-loopback interfaces until ctx cancels.
func (a *Advertiser) Run(ctx context.Context) {
	addr, err := net.ResolveUDPAddr("udp4", mdnsAddr)
	if err != nil {
		return
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return
	}

	started := 0
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 || ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		ip := firstIPv4(ifi)
		if ip == nil {
			continue
		}
		ifiCopy := ifi
		ipCopy := ip
		conn, lerr := net.ListenMulticastUDP("udp4", &ifiCopy, addr)
		if lerr != nil {
			continue
		}
		started++
		go a.serveInterface(ctx, conn, addr, ipCopy)
	}
	if started == 0 {
		go a.broadcastOnly(ctx, addr)
	} else {
		log.Printf("mdns: advertising %s (%s:%d) on %d interface(s)", serviceType, a.host, a.port, started)
	}
}

// broadcastOnly sends unsolicited IPv4 mDNS announcements from an ephemeral UDP socket
// when port 5353 is already held by a root daemon (e.g. FreeBSD mDNSResponderPosix).
func (a *Advertiser) broadcastOnly(ctx context.Context, mcast *net.UDPAddr) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return
	}
	type target struct {
		ip   net.IP
		conn *net.UDPConn
	}
	var targets []target
	for _, ifi := range ifaces {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 || ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		ip := firstIPv4(ifi)
		if ip == nil {
			continue
		}
		conn, lerr := net.ListenUDP("udp4", &net.UDPAddr{IP: ip, Port: 0})
		if lerr != nil {
			continue
		}
		targets = append(targets, target{ip: ip, conn: conn})
	}
	if len(targets) == 0 {
		log.Printf("mdns: no IPv4 multicast interfaces available")
		return
	}
	defer func() {
		for _, t := range targets {
			_ = t.conn.Close()
		}
	}()
	log.Printf("mdns: broadcasting %s (%s:%d) on %d interface(s)", serviceType, a.host, a.port, len(targets))

	sendAll := func() {
		for _, t := range targets {
			pkt := a.buildResponse(0, t.ip)
			_, _ = t.conn.WriteToUDP(pkt, mcast)
		}
	}
	sendAll()
	// RFC 6762 exponential backoff: 2s -> 4s -> 8s -> 16s -> 32s -> 60s steady-state
	delay := 2 * time.Second
	for {
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			sendAll()
			if delay < 60*time.Second {
				delay *= 2
				if delay > 60*time.Second {
					delay = 60 * time.Second
				}
			}
		}
	}
}

func (a *Advertiser) serveInterface(ctx context.Context, conn *net.UDPConn, mcast *net.UDPAddr, ip net.IP) {
	defer conn.Close()
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	// Send initial unsolicited announcement + periodic refresh
	announce := a.buildResponse(0, ip)
	_, _ = conn.WriteToUDP(announce, mcast)

	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = conn.WriteToUDP(announce, mcast)
			}
		}
	}()

	buf := make([]byte, 4096)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if n < 12 {
			continue
		}
		flags := binary.BigEndian.Uint16(buf[2:4])
		if flags&0x8000 != 0 {
			continue // ignore responses
		}
		if a.matchesQuery(buf[:n]) {
			txID := binary.BigEndian.Uint16(buf[0:2])
			_, _ = conn.WriteToUDP(a.buildResponse(txID, ip), mcast)
		}
	}
}

func (a *Advertiser) fullInstance() string {
	return a.instance + "." + serviceType
}

func (a *Advertiser) matchesQuery(pkt []byte) bool {
	qdCount := int(binary.BigEndian.Uint16(pkt[4:6]))
	off := 12
	wantInst := strings.ToLower(a.fullInstance())
	wantHost := strings.ToLower(a.host)
	for i := 0; i < qdCount && off < len(pkt); i++ {
		name, next, ok := decodeName(pkt, off)
		if !ok || next+4 > len(pkt) {
			return false
		}
		qtype := binary.BigEndian.Uint16(pkt[next : next+2])
		off = next + 4
		low := strings.ToLower(name)
		if low == serviceType && (qtype == typePTR || qtype == typeANY) {
			return true
		}
		if low == wantInst && (qtype == typeSRV || qtype == typeTXT || qtype == typeANY) {
			return true
		}
		if low == wantHost && (qtype == typeA || qtype == typeANY) {
			return true
		}
	}
	return false
}

func (a *Advertiser) buildResponse(txID uint16, ip net.IP) []byte {
	ip4 := ip.To4()
	if ip4 == nil {
		return nil
	}
	var out []byte
	hdr := make([]byte, 12)
	binary.BigEndian.PutUint16(hdr[0:2], txID)
	binary.BigEndian.PutUint16(hdr[2:4], 0x8400) // authoritative response
	binary.BigEndian.PutUint16(hdr[6:8], 4)      // 4 answer RRs (PTR, SRV, TXT, A)
	out = append(out, hdr...)

	fullInst := a.fullInstance()

	// 1. PTR: _perchframe._tcp.local. -> <instance>._perchframe._tcp.local.
	out = appendRR(out, serviceType, typePTR, classIN, 120, encodeName(fullInst))

	// 2. SRV: <instance>._perchframe._tcp.local. -> priority=0 weight=0 port host
	var srv []byte
	srv = append(srv, 0, 0, 0, 0, byte(a.port>>8), byte(a.port))
	srv = append(srv, encodeName(a.host)...)
	out = appendRR(out, fullInst, typeSRV, classFlush, 120, srv)

	// 3. TXT: key=value strings
	var txt []byte
	for _, s := range a.txt {
		if len(s) > 255 {
			s = s[:255]
		}
		txt = append(txt, byte(len(s)))
		txt = append(txt, s...)
	}
	out = appendRR(out, fullInst, typeTXT, classFlush, 120, txt)

	// 4. A: <host>.local. -> IPv4
	out = appendRR(out, a.host, typeA, classFlush, 120, ip4)
	return out
}

func appendRR(dst []byte, name string, rrType, rrClass uint16, ttl uint32, rdata []byte) []byte {
	dst = append(dst, encodeName(name)...)
	meta := make([]byte, 10)
	binary.BigEndian.PutUint16(meta[0:2], rrType)
	binary.BigEndian.PutUint16(meta[2:4], rrClass)
	binary.BigEndian.PutUint32(meta[4:8], ttl)
	binary.BigEndian.PutUint16(meta[8:10], uint16(len(rdata)))
	dst = append(dst, meta...)
	dst = append(dst, rdata...)
	return dst
}

func encodeName(name string) []byte {
	trimmed := strings.TrimSuffix(name, ".")
	if trimmed == "" {
		return []byte{0}
	}
	parts := strings.Split(trimmed, ".")
	var out []byte
	for _, p := range parts {
		if len(p) > 63 {
			p = p[:63]
		}
		out = append(out, byte(len(p)))
		out = append(out, p...)
	}
	out = append(out, 0)
	return out
}

func decodeName(pkt []byte, off int) (string, int, bool) {
	var labels []string
	jumped := false
	endOff := off
	for steps := 0; steps < 64 && off < len(pkt); steps++ {
		l := int(pkt[off])
		if l == 0 {
			if !jumped {
				endOff = off + 1
			}
			return strings.Join(labels, ".") + ".", endOff, true
		}
		if l&0xC0 == 0xC0 {
			if off+1 >= len(pkt) {
				return "", 0, false
			}
			ptr := int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3FFF)
			if !jumped {
				endOff = off + 2
				jumped = true
			}
			off = ptr
			continue
		}
		off++
		if off+l > len(pkt) {
			return "", 0, false
		}
		labels = append(labels, string(pkt[off:off+l]))
		off += l
	}
	return "", 0, false
}

func firstIPv4(ifi net.Interface) net.IP {
	addrs, err := ifi.Addrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok {
			if v4 := ipnet.IP.To4(); v4 != nil && !v4.IsLoopback() {
				return v4
			}
		}
	}
	return nil
}

// String returns a human-readable summary of the advertised mDNS record.
func (a *Advertiser) String() string {
	return fmt.Sprintf("%s -> %s:%d", a.fullInstance(), a.host, a.port)
}
