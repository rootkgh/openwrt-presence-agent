package dhcp

import (
	"testing"
	"time"
)

func TestParseLeases(t *testing.T) {
	now := time.Unix(1800000000, 0)
	data := []byte("0 d0:04:b0:15:59:8d 192.168.1.139 phone 01:d0:04:b0:15:59:8d\n" +
		"1800000100 00:11:22:33:44:55 192.168.1.10 * *\n" +
		"1799999999 00:11:22:33:44:66 192.168.1.11 expired *\n" +
		"bad 00:11:22:33:44:77 192.168.1.12 invalid *\n")
	got, err := ParseLeases(data, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d leases, want 2", len(got))
	}
	if got["mac:d0:04:b0:15:59:8d"] != (Metadata{Hostname: "phone", IPAddress: "192.168.1.139"}) {
		t.Fatalf("unexpected phone metadata: %#v", got["mac:d0:04:b0:15:59:8d"])
	}
	if got["mac:00:11:22:33:44:55"].Hostname != "" {
		t.Fatal("wildcard hostname must be empty")
	}
}

func TestParseLeasesLimit(t *testing.T) {
	data := []byte("0 d0:04:b0:15:59:8d 192.168.1.139 phone *\n0 00:11:22:33:44:55 192.168.1.10 tablet *\n")
	if _, err := ParseLeases(data, time.Now(), 1); err == nil {
		t.Fatal("expected client limit error")
	}
}
