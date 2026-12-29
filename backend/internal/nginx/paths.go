// Package nginx renders include files and applies them safely.
package nginx

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var fileRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,100}\.conf$`)

// DefaultFileName is used when a domain is registered without an include file.
func DefaultFileName(domain string) string {
	return strings.ReplaceAll(domain, "*", "wildcard") + ".conf"
}

// ResolveIncludePath turns user input (a file name or an absolute path) into an
// absolute path that is guaranteed to be a *.conf file directly inside dir.
// dir must already be absolute and cleaned.
func ResolveIncludePath(dir, domain, input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		input = DefaultFileName(domain)
	}
	if !strings.Contains(input, "/") {
		input = filepath.Join(dir, input)
	}
	if !filepath.IsAbs(input) {
		return "", fmt.Errorf("include file must be a file name or an absolute path inside %s", dir)
	}
	p := filepath.Clean(input)
	if filepath.Dir(p) != dir {
		return "", fmt.Errorf("include file must be located directly inside %s", dir)
	}
	if !fileRe.MatchString(filepath.Base(p)) {
		return "", fmt.Errorf("include file name must end in .conf and use only letters, digits, '.', '-' and '_'")
	}
	return p, nil
}
