package main

import (
	"fmt"
	"time"

	netkit "github.com/CanerHuang/test"
)

func main() {
	fmt.Println("=== Host Info ===")
	hostname, _ := netkit.GetHostname()
	fmt.Printf("Hostname: %s\n", hostname)

	localIP, err := netkit.GetLocalIP()
	if err != nil {
		fmt.Printf("Local IP: Error: %v\n", err)
	} else {
		fmt.Printf("Local IP: %s\n", localIP)
	}

	macs, _ := netkit.GetMacAddresses()
	fmt.Printf("MAC Addresses: %v\n", macs)

	fmt.Println("\n=== Network Info ===")
	fmt.Println("Fetching Public IP...")
	publicIP, err := netkit.GetPublicIP()
	if err != nil {
		fmt.Printf("Public IP: Error: %v\n", err)
	} else {
		fmt.Printf("Public IP: %s\n", publicIP)
	}

	fmt.Println("\n=== Network Tools ===")
	domain := "google.com"
	ips, _ := netkit.DNSLookup(domain)
	fmt.Printf("DNS Lookup for %s: %v\n", domain, ips)

	target := "1.1.1.1:53"
	fmt.Printf("TCP Ping to %s...\n", target)
	duration, err := netkit.TCPPing(target, 2*time.Second)
	if err != nil {
		fmt.Printf("TCP Ping failed: %v\n", err)
	} else {
		fmt.Printf("TCP Ping success: %v\n", duration)
	}

	portOpen := netkit.IsPortOpen("1.1.1.1", "53", 2*time.Second)
	fmt.Printf("Is port 53 open on 1.1.1.1? %v\n", portOpen)
}
