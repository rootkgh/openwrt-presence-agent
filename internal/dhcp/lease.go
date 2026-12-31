// Package dhcp reads dnsmasq lease metadata independently of presence providers.
package dhcp

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/theoabw/openwrt-presence-agent/internal/identity"
)

type Metadata struct {
	Hostname  string
	IPAddress string
}

// ParseLeases parses dnsmasq lease records: expiry MAC IP hostname client-id.
// Expiry 0 means the lease does not expire. Invalid and expired records are ignored.
func ParseLeases(data []byte, now time.Time, limit int) (map[string]Metadata, error) {
	if limit < 1 {
		return nil, fmt.Errorf("lease limit must be positive")
	}
	out := make(map[string]Metadata)
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		expiry, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || (expiry != 0 && expiry <= now.Unix()) {
			continue
		}
		ip := net.ParseIP(fields[2])
		if ip == nil {
			continue
		}
		id, err := identity.ClientID(fields[1])
		if err != nil {
			continue
		}
		hostname := ""
		if len(fields) >= 4 && fields[3] != "*" && len(fields[3]) <= 253 {
			hostname = fields[3]
		}
		// Keep the latest valid record for duplicate MAC entries.
		out[id] = Metadata{Hostname: hostname, IPAddress: ip.String()}
		if len(out) > limit {
			return nil, fmt.Errorf("DHCP lease count exceeds client limit")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
