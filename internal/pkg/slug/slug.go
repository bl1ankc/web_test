package slug

import (
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// FromTitle builds a URL-safe slug; appends a short unique suffix to reduce collisions.
func FromTitle(title string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if r == ' ' || r == '-' || r == '_' {
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "post"
	}
	return s + "-" + uuid.New().String()[:8]
}
