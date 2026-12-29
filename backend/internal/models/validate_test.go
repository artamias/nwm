package models

import "testing"

func TestNormalizeAddress(t *testing.T) {
	ok := map[string]string{
		"10.255.0.0/16":     "10.255.0.0/16",
		"192.168.100.7/24":  "192.168.100.0/24",
		" 103.10.10.10 ":    "103.10.10.10",
		"2001:DB8::1":       "2001:db8::1",
		"2001:db8:0:0::/32": "2001:db8::/32",
		"::ffff:1.2.3.4":    "1.2.3.4",
		"1.2.3.4/32":        "1.2.3.4/32",
	}
	for in, want := range ok {
		got, err := NormalizeAddress(in)
		if err != nil || got != want {
			t.Errorf("NormalizeAddress(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "999.1.1.1", "1.2.3", "0.0.0.0/0", "::/0", "1.2.3.4/33", "fe80::1%eth0", "::ffff:1.2.3.0/120", "a;b", "1.2.3.4; deny all"} {
		if got, err := NormalizeAddress(in); err == nil {
			t.Errorf("NormalizeAddress(%q) = %q, want error", in, got)
		}
	}
}

func TestNormalizeDomain(t *testing.T) {
	for in, want := range map[string]string{"App.Example.COM": "app.example.com", "*.example.com": "*.example.com", "localhost": "localhost"} {
		if got, err := NormalizeDomain(in); err != nil || got != want {
			t.Errorf("NormalizeDomain(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "bad_domain", "a b.com", "-a.com", "a..com", "a.com;rm", "*.*.com", "exa*mple.com", "a.com/../x"} {
		if got, err := NormalizeDomain(in); err == nil {
			t.Errorf("NormalizeDomain(%q) = %q, want error", in, got)
		}
	}
}
