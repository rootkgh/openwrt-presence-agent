package dhcp

import (
	"strings"
	"testing"
	"time"
)

func TestParseLeasesNormalizesAndFiltersMetadata(t *testing.T) {
	now := time.Unix(1_800_000_000, 0).UTC()
	input := strings.Join([]string{
		"1800000100 AA:BB:CC:DD:EE:FF 192.168.1.10 phone *",
		"1800000100 00:11:22:33:44:55 192.168.1.11 * *",
		"1799999999 00:11:22:33:44:66 192.168.1.12 expired *",
		"0 00:11:22:33:44:77 192.168.1.13 permanent *",
		"invalid 00:11:22:33:44:88 192.168.1.14 bad-time *",
		"1800000100 invalid 192.168.1.15 bad-mac *",
		"1800000100 00:11:22:33:44:99 not-an-ip bad-ip *",
	}, "\n")

	got, err := ParseLeases(strings.NewReader(input), now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d leases, want 3: %#v", len(got), got)
	}

	phone := got["mac:aa:bb:cc:dd:ee:ff"]
	if phone.ClientID == "" || phone.IPAddress != "192.168.1.10" || phone.Hostname != "phone" {
		t.Fatalf("phone lease = %#v", phone)
	}
	unnamed := got["mac:00:11:22:33:44:55"]
	if unnamed.IPAddress != "192.168.1.11" || unnamed.Hostname != "" {
		t.Fatalf("unnamed lease = %#v", unnamed)
	}
	permanent := got["mac:00:11:22:33:44:77"]
	if permanent.IPAddress != "192.168.1.13" || !permanent.ExpiresAt.IsZero() {
		t.Fatalf("permanent lease = %#v", permanent)
	}
}

func TestParseLeasesEnforcesUniqueClientLimit(t *testing.T) {
	input := strings.Join([]string{
		"0 00:00:00:00:00:01 192.168.1.1 one *",
		"0 00:00:00:00:00:02 192.168.1.2 two *",
	}, "\n")
	if _, err := ParseLeases(strings.NewReader(input), time.Now(), 1); err == nil {
		t.Fatal("expected lease limit error")
	}
}

func TestParseLeasesAllowsDuplicateMACWithoutInflatingLimit(t *testing.T) {
	input := strings.Join([]string{
		"0 00:00:00:00:00:01 192.168.1.1 old *",
		"0 00:00:00:00:00:01 192.168.1.2 new *",
	}, "\n")
	got, err := ParseLeases(strings.NewReader(input), time.Now(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["mac:00:00:00:00:00:01"].Hostname != "new" {
		t.Fatalf("duplicate MAC result = %#v", got)
	}
}

func TestParseLeasesRejectsInvalidLimit(t *testing.T) {
	if _, err := ParseLeases(strings.NewReader(""), time.Now(), 0); err == nil {
		t.Fatal("expected invalid limit error")
	}
}
