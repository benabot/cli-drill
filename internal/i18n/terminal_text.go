package i18n

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/benabot/cli-drill/internal/terminalinput"
)

// TerminalValue escapes controls in dynamic diagnostics before styling. It
// keeps printable Unicode and distinguishes invalid bytes from a literal �.
func TerminalValue(value string) string {
	var out strings.Builder
	for len(value) > 0 {
		r, n := utf8.DecodeRuneInString(value)
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&out, "\\x%02x", value[0])
		case r == '\n':
			out.WriteString(`\n`)
		case r == '\r':
			out.WriteString(`\r`)
		case r == '\t':
			out.WriteString(`\t`)
		case terminalinput.UnsafeRune(r):
			if r < 0x80 {
				fmt.Fprintf(&out, "\\x%02x", r)
			} else {
				fmt.Fprintf(&out, "\\u%04x", r)
			}
		default:
			out.WriteString(value[:n])
		}
		value = value[n:]
	}
	return out.String()
}
