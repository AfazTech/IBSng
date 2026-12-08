package legacyutil

import (
	"net/netip"
	"testing"
)

func TestLegacyAddressFixtures(t *testing.T) {
	for _, c := range []struct {
		in, out string
		review  bool
	}{
		{"127", "127.0.0.0/32", false}, {"127.1", "127.1.0.0/32", false}, {"001.002.003.004", "1.2.3.4/32", false},
		{"255.255.255.255", "255.255.255.255/32", false}, {"4294967295", "255.255.255.255/32", false}, {"4294967296", "0000:0000:0000:0000:0000:0001:0000:0000/128", false},
		{"0xffffffff", "255.255.255.255/32", false}, {"0x100000000", "0000:0000:0000:0000:0000:0001:0000:0000/128", false},
		{"2001:db8::", "2001:0db8:0000:0000:0000:0000:0000:0000/128", false}, {"::ffff:192.0.2.1", "0000:0000:0000:0000:0000:ffff:c000:0201/128", false},
		{"192.0.2.0/255.255.255.0", "192.0.2.0/24", false}, {"192.0.2.0-192.0.2.255", "192.0.2.0/24", false},
		{"192.0.2.0-192.0.2.2", "192.0.2.0/30", true},
		{"2001:db8::/32", "2001:0db8:0000:0000:0000:0000:0000:0000/32", false},
		{"0.0.0.0/0", "0.0.0.0/0", false}, {"::/0", "0000:0000:0000:0000:0000:0000:0000:0000/0", false},
	} {
		got, err := ParseLegacyAddress(c.in)
		if err != nil || got.LegacyFormat() != c.out || got.RequiresReview != c.review {
			t.Fatal(c, got, err)
		}
		if _, err := got.ActivationPrefix(); (err != nil) != c.review {
			t.Fatal(c, err)
		}
	}
	for _, s := range []string{"", "-1", "192.0.2.1/24", "192.0.2.0/255.0.255.0", "1.2.3.256", "1.2.3.4.5", "::1%lo", "::1/129", "1.2.3.4/", "1.2.3.4/33", "::1-::2", "192.0.2.2-192.0.2.0", "0x", "0xzz", "340282366920938463463374607431768211456"} {
		if _, err := ParseLegacyAddress(s); err == nil {
			t.Fatal(s)
		}
	}
}

func TestPrefixBounds(t *testing.T) {
	p := netip.MustParsePrefix("192.0.2.0/30")
	a, e := EnumeratePrefix(p, 4)
	if e != nil || len(a) != 4 || a[3].String() != "192.0.2.3" {
		t.Fatal(a, e)
	}
	for _, v := range []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0"), netip.MustParsePrefix("192.0.2.1/30"), {}} {
		if _, err := EnumeratePrefix(v, 4); err == nil {
			t.Fatal(v)
		}
	}
	if _, err := EnumeratePrefix(p, 3); err == nil {
		t.Fatal("limit")
	}
	if !ContainsPrefix(p, netip.MustParsePrefix("192.0.2.2/31")) || ContainsPrefix(p, netip.MustParsePrefix("192.0.2.0/29")) || ContainsPrefix(p, netip.MustParsePrefix("::ffff:192.0.2.1/128")) {
		t.Fatal("membership")
	}
	if _, err := (AddressObservation{Prefix: p, RequiresReview: true}).ActivationPrefix(); err == nil {
		t.Fatal("ambiguous activation")
	}
	if (AddressObservation{}).LegacyFormat() != "" {
		t.Fatal("invalid observation")
	}
}

func FuzzLegacyAddress(f *testing.F) {
	for _, s := range []string{"127", "::1", "192.0.2.0-192.0.2.2", "192.0.2.0/24", "0xffffffff", "bad"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		o, err := ParseLegacyAddress(s)
		if err == nil {
			p, e := o.ActivationPrefix()
			if e == nil && (!p.IsValid() || p != p.Masked() || o.RequiresReview) {
				t.Fatal("unsafe prefix")
			}
		}
	})
}
