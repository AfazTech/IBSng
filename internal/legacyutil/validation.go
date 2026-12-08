package legacyutil

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrValidation = errors.New("invalid legacy value")
	macPattern    = regexp.MustCompile("^[0-9A-Fa-f]{2}(:[0-9A-Fa-f]{2}){5}$")
	namePattern   = regexp.MustCompile("^[a-zA-Z0-9_-]+$")
	emailPattern  = regexp.MustCompile("^([a-zA-Z0-9][a-zA-Z0-9._-]*)@([a-zA-Z0-9_-]+\\.[a-zA-Z0-9._-]+)$")
)

// LegacyMAC preserves the Python regex's terminal-newline quirk for inspection.
// ValidMAC is the strict form required for a live device identifier.
func LegacyMAC(s string) bool       { return macPattern.MatchString(strings.TrimSuffix(s, "\n")) }
func ValidMAC(s string) bool        { return macPattern.MatchString(s) }
func ValidLegacyName(s string) bool { return namePattern.MatchString(s) }

// LegacyInteger is a bounded compatibility conversion, not a financial parser.
func LegacyInteger(s string) int64 {
	s, _, _ = strings.Cut(s, ".")
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// LegacyEmail retains empty optional values and original ASCII validation.
func LegacyEmail(s string) (local, domain string, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", nil
	}
	m := emailPattern.FindStringSubmatch(s)
	if len(m) != 3 {
		return "", "", ErrValidation
	}
	return m[1], m[2], nil
}

func ValidDBBool(s string) bool { return s == "t" || s == "f" }
func ValidComparison(s string) bool {
	switch s {
	case "=", "<", ">", "<=", ">=":
		return true
	}
	return false
}
func FilterASCIIAlnum(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func ValidateReportPage(from, to int64) error {
	if from < 0 || to < from || to > 50*1024*1024 || to-from > 3000 {
		return ErrValidation
	}
	return nil
}

// LegacyXMLRPCList matches the old lexicographic-key test; 11 or more
// elements remained a dictionary even when their indices were consecutive.
// Modern clients should use explicit arrays, not this historical adapter.
func LegacyXMLRPCList[T any](m map[string]T) ([]T, bool) {
	if len(m) > 10 {
		return nil, false
	}
	out := make([]T, len(m))
	for i := range out {
		v, ok := m[strconv.Itoa(i)]
		if !ok {
			return nil, false
		}
		out[i] = v
	}
	return out, true
}
