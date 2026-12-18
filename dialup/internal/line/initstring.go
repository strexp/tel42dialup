package line

import (
	"regexp"
	"strings"
)

var s0Command = regexp.MustCompile(`(?i)S0\s*=`)

// decodeInitString follows agetty's --init-string decoding: \\ becomes a
// backslash and up to three octal digits become one byte.
func decodeInitString(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			i++
			continue
		}
		i++
		if i < len(s) && s[i] == '\\' {
			b.WriteByte('\\')
			i++
			continue
		}
		start := i
		value := 0
		for n := 0; n < 3 && i < len(s) && s[i] >= '0' && s[i] <= '7'; n++ {
			value = value*8 + int(s[i]-'0')
			i++
		}
		if i == start {
			b.WriteByte('\\')
			continue
		}
		b.WriteByte(byte(value))
	}
	return b.String()
}

// prepareInitString decodes the configured init string, terminates it with
// a newline, and adds ATS0=1 when no S0 command is present. Without S0 the
// modem never answers an incoming call.
func prepareInitString(raw string) string {
	s := decodeInitString(raw)
	if s != "" && !strings.HasSuffix(s, "\n") && !strings.HasSuffix(s, "\r") {
		s += "\n"
	}
	if !s0Command.MatchString(s) {
		s += "ATS0=1\n"
	}
	return s
}
