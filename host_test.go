package netkit

import (
	"net"
	"testing"
)

func TestGetHostname(t *testing.T) {
	hostname, err := GetHostname()
	if err != nil {
		t.Fatalf("GetHostname failed: %v", err)
	}
	if hostname == "" {
		t.Error("Expected non-empty hostname")
	}
}

func TestGetLocalIP(t *testing.T) {
	ipStr, err := GetLocalIP()
	if err != nil {
		t.Skipf("GetLocalIP failed (might be no active network): %v", err)
	}
	ip := net.ParseIP(ipStr)
	if ip == nil || ip.To4() == nil {
		t.Errorf("GetLocalIP returned invalid IPv4 address: %v", ipStr)
	}
}

func TestGetMacAddresses(t *testing.T) {
	macs, err := GetMacAddresses()
	if err != nil {
		t.Fatalf("GetMacAddresses failed: %v", err)
	}
	for _, mac := range macs {
		if _, err := net.ParseMAC(mac); err != nil {
			t.Errorf("Invalid MAC address returned: %v", mac)
		}
	}
}
