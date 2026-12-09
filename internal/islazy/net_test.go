package islazy

import "testing"

func TestIpsInCIDRSlash16KeepsInnerEdgeAddresses(t *testing.T) {
	ips, err := IpsInCIDR("10.0.0.0/16")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Only the true network and broadcast addresses are excluded.
	if len(ips) != 65534 {
		t.Fatalf("expected 65534 usable addresses, got %d", len(ips))
	}
	set := make(map[string]bool, len(ips))
	for _, ip := range ips {
		set[ip] = true
	}
	for _, want := range []string{"10.0.0.1", "10.0.1.0", "10.0.2.255", "10.0.255.254"} {
		if !set[want] {
			t.Errorf("usable address %s wrongly excluded", want)
		}
	}
	for _, unwanted := range []string{"10.0.0.0", "10.0.255.255"} {
		if set[unwanted] {
			t.Errorf("network/broadcast address %s should be excluded", unwanted)
		}
	}
}

func TestIpsInCIDRSlash24(t *testing.T) {
	ips, err := IpsInCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 254 {
		t.Fatalf("expected 254 usable addresses, got %d", len(ips))
	}
}

func TestIpsInCIDRSlash31(t *testing.T) {
	ips, err := IpsInCIDR("192.168.1.0/31")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 2 {
		t.Fatalf("expected 2 addresses for /31, got %d", len(ips))
	}
}
