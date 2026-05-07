package util

import (
	"strings"
	"unicode"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// NormalizeText strips diacritics, lowercases and trims — mirrors Java's Normalizer approach.
func NormalizeText(text string) string {
	if text == "" {
		return ""
	}
	// NFD decomposition + strip combining marks
	t := transform.Chain(norm.NFD, transform.RemoveFunc(isMn), norm.NFC)
	result, _, _ := transform.String(t, text)
	return strings.ToLower(strings.TrimSpace(result))
}

func isMn(r rune) bool {
	return unicode.Is(unicode.Mn, r)
}

// NormalizeEmail normalises a Gmail address (strip dots, alias) and lowercases.
func NormalizeEmail(email string) string {
	if email == "" {
		return ""
	}
	email = strings.TrimSpace(strings.ToLower(email))
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return email
	}
	local, domain := parts[0], parts[1]
	if domain == "gmail.com" {
		local = strings.SplitN(local, "+", 2)[0]
		local = strings.ReplaceAll(local, ".", "")
	}
	return local + "@" + domain
}

// Slugify converts a string to a URL-friendly slug.
func Slugify(s string) string {
	s = NormalizeText(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteRune('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
