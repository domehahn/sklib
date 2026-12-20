package spec

import (
	"fmt"
	"strconv"
	"strings"
)

// IsSemVer returns true if value is a valid SemVer string (stable or pre-release/build).
// Leading "v" is accepted.
func IsSemVer(value string) bool {
	_, err := parseSemVerParts(value)
	return err == nil
}

// IsStableSemVer returns true if value is a stable SemVer (MAJOR.MINOR.PATCH, no pre-release or build metadata).
// Leading "v" is accepted.
func IsStableSemVer(value string) bool {
	parts, err := parseSemVerParts(value)
	if err != nil {
		return false
	}
	return parts.preRelease == "" && parts.buildMeta == ""
}

// NormalizeVersion strips a leading "v" and validates the result as SemVer.
// Returns an error for empty input, leading "v" with nothing after, or malformed SemVer.
func NormalizeVersion(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("version must not be empty")
	}
	stripped := strings.TrimPrefix(value, "v")
	if stripped == "" {
		return "", fmt.Errorf("version %q is invalid: nothing after leading 'v'", value)
	}
	if _, err := parseSemVerParts(stripped); err != nil {
		return "", fmt.Errorf("version %q is not valid SemVer: %w", value, err)
	}
	return stripped, nil
}

// CompareVersionsSafe compares two SemVer strings by SemVer 2.0.0 precedence (section 11): MAJOR, MINOR and PATCH numerically; a version
// with a pre-release ranks below the same version without one; pre-release identifiers compare left to right, numeric ones numerically and
// below alphanumeric ones (ASCII order), and a longer set wins when all preceding identifiers are equal. Build metadata is ignored.
// Returns -1 if a < b, 0 if a == b, 1 if a > b, and an error if either value is not valid SemVer.
func CompareVersionsSafe(a, b string) (int, error) {
	pa, err := parseSemVerParts(a)
	if err != nil {
		return 0, fmt.Errorf("invalid version %q: %w", a, err)
	}
	pb, err := parseSemVerParts(b)
	if err != nil {
		return 0, fmt.Errorf("invalid version %q: %w", b, err)
	}
	return comparePrecedence(pa, pb), nil
}

// CompareVersions compares two SemVer strings like CompareVersionsSafe.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
// Panics if either value is not valid SemVer.
//
// Deprecated: use CompareVersionsSafe in all production code. CompareVersions is kept only as a
// sort.Slice convenience where both inputs are guaranteed pre-validated.
func CompareVersions(a, b string) int {
	c, err := CompareVersionsSafe(a, b)
	if err != nil {
		panic(fmt.Sprintf("CompareVersions: %v", err))
	}
	return c
}

// IsPreRelease reports whether value is valid SemVer with a pre-release part (1.2.3-rc.1).
func IsPreRelease(value string) bool {
	parts, err := parseSemVerParts(value)
	return err == nil && parts.preRelease != ""
}

func comparePrecedence(a, b semVerParts) int {
	for _, pair := range [][2]int{{a.major, b.major}, {a.minor, b.minor}, {a.patch, b.patch}} {
		if pair[0] < pair[1] {
			return -1
		}
		if pair[0] > pair[1] {
			return 1
		}
	}
	switch {
	case a.preRelease == "" && b.preRelease == "":
		return 0
	case a.preRelease == "":
		return 1
	case b.preRelease == "":
		return -1
	}
	ai, bi := strings.Split(a.preRelease, "."), strings.Split(b.preRelease, ".")
	for i := 0; i < len(ai) && i < len(bi); i++ {
		if c := compareIdentifier(ai[i], bi[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(ai) < len(bi):
		return -1
	case len(ai) > len(bi):
		return 1
	}
	return 0
}

func compareIdentifier(a, b string) int {
	an, bn := isNumeric(a), isNumeric(b)
	switch {
	case an && bn:
		// No leading zeros (validated), so a longer numeral is larger; equal lengths compare as strings. No overflow for long numerals.
		if len(a) != len(b) {
			if len(a) < len(b) {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	case an:
		return -1
	case bn:
		return 1
	}
	return strings.Compare(a, b)
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// validIdentifiers checks dot-separated SemVer identifiers: non-empty, [0-9A-Za-z-] only, and (pre-release only) numeric ones without
// leading zeros.
func validIdentifiers(s string, numericNoLeadingZero bool) error {
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return fmt.Errorf("empty identifier in %q", s)
		}
		for _, r := range id {
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-') {
				return fmt.Errorf("invalid character %q in identifier %q", r, id)
			}
		}
		if numericNoLeadingZero && isNumeric(id) && len(id) > 1 && id[0] == '0' {
			return fmt.Errorf("leading zero in numeric pre-release identifier %q", id)
		}
	}
	return nil
}

type semVerParts struct {
	major      int
	minor      int
	patch      int
	preRelease string
	buildMeta  string
}

func parseSemVerParts(value string) (semVerParts, error) {
	v := strings.TrimPrefix(value, "v")
	if v == "" {
		return semVerParts{}, fmt.Errorf("empty version string")
	}

	// Split off build metadata (everything after the first "+"; it must not be empty: "1.0.0+" is not SemVer)
	var buildMeta string
	if idx := strings.Index(v, "+"); idx >= 0 {
		buildMeta = v[idx+1:]
		v = v[:idx]
		if err := validIdentifiers(buildMeta, false); err != nil {
			return semVerParts{}, fmt.Errorf("build metadata of %q: %w", value, err)
		}
	}

	// Split off pre-release (after the first "-"; hyphens inside the pre-release are allowed; "1.0.0-" is not SemVer)
	var preRelease string
	if idx := strings.Index(v, "-"); idx >= 0 {
		preRelease = v[idx+1:]
		v = v[:idx]
		if err := validIdentifiers(preRelease, true); err != nil {
			return semVerParts{}, fmt.Errorf("pre-release of %q: %w", value, err)
		}
	}

	segments := strings.Split(v, ".")
	if len(segments) != 3 {
		return semVerParts{}, fmt.Errorf("expected MAJOR.MINOR.PATCH, got %q", value)
	}

	nums := make([]int, 3)
	for i, s := range segments {
		if s == "" {
			return semVerParts{}, fmt.Errorf("empty version segment in %q", value)
		}
		if len(s) > 1 && s[0] == '0' {
			return semVerParts{}, fmt.Errorf("leading zero in version segment %q", s)
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || !isNumeric(s) {
			return semVerParts{}, fmt.Errorf("non-numeric version segment %q in %q", s, value)
		}
		nums[i] = n
	}

	return semVerParts{
		major:      nums[0],
		minor:      nums[1],
		patch:      nums[2],
		preRelease: preRelease,
		buildMeta:  buildMeta,
	}, nil
}
