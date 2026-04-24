package netkit

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// GetPublicIP retrieves the external public IP address using the ipify API.
func GetPublicIP() (string, error) {
	return GetPublicIPWithContext(context.Background())
}

// GetPublicIPWithContext retrieves the external public IP address with context for cancellation/timeout.
func GetPublicIPWithContext(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.ipify.org", nil)
	if err != nil {
		return "", err
	}

	client := &http.Client{
		Timeout: 5 * time.Second, // default timeout if context doesn't have one
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	ip, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(ip), nil
}

// TCPPing attempts to establish a TCP connection to the specified address (e.g., "192.168.1.1:80").
// It returns the duration it took to connect, or an error if the connection failed.
func TCPPing(address string, timeout time.Duration) (time.Duration, error) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	return time.Since(start), nil
}

// DNSLookup looks up the A/AAAA records for the given domain name.
func DNSLookup(domain string) ([]string, error) {
	return net.LookupHost(domain)
}

// IsPortOpen checks if a TCP port is open on a host.
func IsPortOpen(host string, port string, timeout time.Duration) bool {
	address := net.JoinHostPort(host, port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// LookupTXT looks up the DNS TXT records for the given domain name.
func LookupTXT(domain string) ([]string, error) {
	return net.LookupTXT(domain)
}
