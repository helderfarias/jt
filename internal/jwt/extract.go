package jwt

import (
	"regexp"
)

func Extract(raw string) string {
	re := regexp.MustCompile(`Bearer\s+([^\s'"]+)`)

	matches := re.FindStringSubmatch(raw)

	if len(matches) > 1 {
		return matches[1]
	}

	return raw
}
