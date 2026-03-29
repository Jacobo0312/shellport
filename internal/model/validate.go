package model

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	// safeHostRe matches valid hostnames, IPs, and IPv6 addresses.
	safeHostRe = regexp.MustCompile(`^[a-zA-Z0-9.:_\[\]-]+$`)

	// safeUserRe matches valid SSH usernames.
	safeUserRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

	// safeIDRe matches valid host IDs (slug format).
	safeIDRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

// ValidateHost checks that a Host entry has safe, well-formed fields.
// This prevents SSH argument injection and path traversal attacks.
func ValidateHost(h Host) error {
	if h.Host == "" {
		return fmt.Errorf("host is required")
	}
	if !safeHostRe.MatchString(h.Host) {
		return fmt.Errorf("invalid host %q: must contain only alphanumeric, dots, colons, hyphens, underscores, brackets", h.Host)
	}

	if h.User != "" && !safeUserRe.MatchString(h.User) {
		return fmt.Errorf("invalid user %q: must contain only alphanumeric, dots, hyphens, underscores", h.User)
	}

	if h.Port != "" {
		p, err := strconv.Atoi(h.Port)
		if err != nil || p < 1 || p > 65535 {
			return fmt.Errorf("invalid port %q: must be a number between 1 and 65535", h.Port)
		}
	}

	if h.IdentityFile != "" {
		if strings.ContainsAny(h.IdentityFile, "\x00;&|`$()") {
			return fmt.Errorf("invalid identity file path %q: contains dangerous characters", h.IdentityFile)
		}
	}

	if h.ID != "" && !safeIDRe.MatchString(h.ID) {
		return fmt.Errorf("invalid host ID %q: must contain only alphanumeric, dots, hyphens, underscores", h.ID)
	}

	return nil
}
