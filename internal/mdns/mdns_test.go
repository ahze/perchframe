package mdns

import (
	"encoding/binary"
	"net"
	"testing"
)

func TestMatchesQueryAndBuildResponse(t *testing.T) {
	adv := NewAdvertiser(":8082", "Backyard Birds")

	// Construct a minimal mDNS PTR query for _perchframe._tcp.local.
	var q []byte
	hdr := make([]byte, 12)
	binary.BigEndian.PutUint16(hdr[4:6], 1) // 1 question
	q = append(q, hdr...)
	q = append(q, encodeName(serviceType)...)
	q = append(q, 0, typePTR, 0, classIN)

	if !adv.matchesQuery(q) {
		t.Fatalf("expected query for %s to match", serviceType)
	}

	resp := adv.buildResponse(0, net.ParseIP("192.168.1.50"))
	if len(resp) < 60 {
		t.Fatalf("expected valid mDNS response packet, got %d bytes", len(resp))
	}
	if binary.BigEndian.Uint16(resp[6:8]) != 4 {
		t.Fatalf("expected 4 answer records (PTR, SRV, TXT, A)")
	}
}
