package netkit

import (
	"fmt"
	"net"
	"os"
)

// GetHostname returns the hostname of the current machine.
func GetHostname() (string, error) {
	return os.Hostname()
}

// GetLocalIP returns the first non-loopback IPv4 address found on the system.
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, address := range addrs {
		// check the address type and if it is not a loopback
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no local IPv4 address found")
}

// GetMacAddresses returns a list of MAC addresses for all active network interfaces.
func GetMacAddresses() ([]string, error) {
	var macs []string
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, i := range interfaces {
		if i.Flags&net.FlagUp != 0 && i.HardwareAddr != nil {
			macs = append(macs, i.HardwareAddr.String())
		}
	}
	return macs, nil
}
