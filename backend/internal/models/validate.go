package models

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

var domainRe = regexp.MustCompile(`^(\*\.)?[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

// NormalizeDomain validates an Nginx server name (a leading "*." wildcard is allowed).
func NormalizeDomain(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "", fmt.Errorf("domain name is required")
	}
	if len(s) > 253 || !domainRe.MatchString(s) {
		return "", fmt.Errorf("%q is not a valid domain name", s)
	}
	return s, nil
}

// NormalizeAddress validates an IPv4/IPv6 address or CIDR range and returns its canonical form.
func NormalizeAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("IP address is required")
	}
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return "", fmt.Errorf("%q is not a valid CIDR range", s)
		}
		if p.Addr().Is4In6() {
			return "", fmt.Errorf("IPv4-mapped IPv6 ranges are not supported; use the IPv4 form")
		}
		if p.Bits() == 0 {
			return "", fmt.Errorf("a /0 range would allow everyone")
		}
		return p.Masked().String(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil || a.Zone() != "" {
		return "", fmt.Errorf("%q is not a valid IP address", s)
	}
	return a.Unmap().String(), nil
}
