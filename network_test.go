package netkit

import (
	"testing"
	"time"
)

func TestGetPublicIP(t *testing.T) {
	ip, err := GetPublicIP()
	if err != nil {
		t.Skipf("GetPublicIP failed (might be no internet or API rate limit): %v", err)
	}
	if ip == "" {
		t.Error("Expected non-empty public IP")
	}
}

func TestTCPPing(t *testing.T) {
	// Use a reliable public service for testing
	duration, err := TCPPing("1.1.1.1:53", 2*time.Second)
	if err != nil {
		t.Skipf("TCPPing failed (might be blocked by firewall): %v", err)
	}
	if duration <= 0 {
		t.Error("Expected positive duration for successful ping")
	}

	// Test an unreachable IP
	_, err = TCPPing("192.0.2.1:9999", 100*time.Millisecond) // TEST-NET-1 (should drop)
	if err == nil {
		t.Error("Expected timeout error for unreachable IP")
	}
}

func TestDNSLookup(t *testing.T) {
	ips, err := DNSLookup("google.com")
	if err != nil {
		t.Skipf("DNSLookup failed (might be no internet): %v", err)
	}
	if len(ips) == 0 {
		t.Error("Expected at least one IP for google.com")
	}
}

func TestIsPortOpen(t *testing.T) {
	isOpen := IsPortOpen("1.1.1.1", "53", 2*time.Second)
	if !isOpen {
		t.Skip("1.1.1.1:53 is not open or reachable, skipping test")
	}
	
	isClosed := IsPortOpen("1.1.1.1", "9999", 500*time.Millisecond)
	if isClosed {
		t.Error("Expected port 9999 on 1.1.1.1 to be closed/filtered")
	}
}
