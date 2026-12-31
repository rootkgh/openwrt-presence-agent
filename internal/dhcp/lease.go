// Package dhcp provides provider-independent access to dnsmasq lease metadata.
package dhcp

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/theoabw/openwrt-presence-agent/internal/identity"
)

// Lease contains DHCP metadata for one MAC address. It is metadata only and
// must never be used as evidence that a client is currently present.
type Lease struct {
	ClientID  string
	IPAddress string
	Hostname  string
	ExpiresAt time.Time
}

// ParseLeases parses the dnsmasq lease file. Expiry zero means an infinite
// lease; expired entries and wildcard hostnames are excluded from metadata.
// A missing hostname does not exclude the IP address.
func ParseLeases(r io.Reader, now time.Time, limit int) (map[string]Lease, error) {
	if limit < 1 {
		return nil, fmt.Errorf("lease limit must be positive")
	}

	leases := make(map[string]Lease)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}

		expiry, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || expiry < 0 {
			continue
		}
		if expiry != 0 && !now.Before(time.Unix(expiry, 0)) {
			continue
		}

		clientID, err := identity.ClientID(fields[1])
		if err != nil {
			continue
		}
		ip := net.ParseIP(fields[2])
		if ip == nil {
			continue
		}

		hostname := fields[3]
		if hostname == "*" || len(hostname) > 253 {
			hostname = ""
		}
		lease := Lease{
			ClientID: clientID, IPAddress: ip.String(), Hostname: hostname,
		}
		if expiry != 0 {
			lease.ExpiresAt = time.Unix(expiry, 0).UTC()
		}
		leases[clientID] = lease
		if len(leases) > limit {
			return nil, fmt.Errorf("DHCP lease count exceeds client limit")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan DHCP leases: %w", err)
	}
	return leases, nil
}
