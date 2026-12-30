package domain

import "regexp"

// A message's marks, as the phones draw them (packages/chat/marks.ts): *bold* or **bold**, `code`, "> " a quote.
var (
	bold   = regexp.MustCompile(`(^|[^\pL\pN*])\*\*?([^\s*](?:[^*\n]*[^\s*])?)\*\*?([^\pL\pN*]|$)`)
	double = regexp.MustCompile(`\*\*([^\s*](?:[^*\n]*[^\s*])?)\*\*`)
	rupiah = regexp.MustCompile(`\bRp ?\*(\d[\d.]*)\*`)
	code   = regexp.MustCompile("`([^`\n]+)`")
	quoted = regexp.MustCompile(`(?m)^>(?: |$)`)
)

// PlainMarks is the words alone, for a notification.
func PlainMarks(s string) string {
	s = quoted.ReplaceAllString(s, "")
	// Twice: two bold words share the space between them.
	s = bold.ReplaceAllString(bold.ReplaceAllString(s, "$1$2$3"), "$1$2$3")
	return code.ReplaceAllString(s, "$1")
}

// OneStar writes **bold** as *bold*, read by WhatsApp too, where people paste what they copied, and
// takes an amount's Rp into it.
func OneStar(s string) string {
	return rupiah.ReplaceAllString(double.ReplaceAllString(s, "*$1*"), "*Rp $1*")
}
