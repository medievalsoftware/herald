package format

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/ergochat/irc-go/ircfmt"
)

// IRCToStyled converts IRC formatting codes to a lipgloss-styled string.
// For now, strips formatting and returns plain text. Full color support
// can be layered in later by parsing control codes directly.
func IRCToStyled(text string) string {
	return Strip(text)
}

// Strip removes all IRC formatting codes and control characters from text.
func Strip(text string) string {
	return Clean(ircfmt.Strip(text))
}

// Clean removes control characters from text that Herald did not write.
//
// The terminal acts on escape sequences in anything Herald prints. Without
// this filter, a message from any user can write to the clipboard, change
// the window title, or redraw the screen. An invalid byte becomes U+FFFD,
// because some terminals read the bytes 0x80 to 0x9F as control codes.
//
// Clean also removes the characters that force a display order: the
// embeddings and overrides (U+202A to U+202E) and the isolates (U+2066 to
// U+2069). With an override, a link to "gpj.exe" reads as "exe.jpg" in any
// program that reorders text, such as the link tooltip of the terminal.
// The direction marks (U+200E, U+200F, U+061C) cannot reorder text, and
// right-to-left scripts use them, so they stay.
func Clean(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n', r == 0x2028 || r == 0x2029:
			// The line and paragraph separators are not control characters
			// in Unicode, but a terminal draws them as a space.
			return ' '
		case unicode.IsControl(r):
			return -1
		case r == 0x00AD, r == 0x200B, r == 0x2060, r == 0xFEFF, r == 0x180E:
			// Soft hyphen, zero-width space, word joiner, byte order mark,
			// and Mongolian vowel separator. They change nothing in a
			// terminal, but some terminals draw each as one cell, so their
			// width cannot be known. The joiners U+200C and U+200D stay,
			// because emoji and several scripts need them.
			return -1
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, text)
}

// nickStyles holds pre-computed styles for nick coloring.
var nickStyles = buildNickStyles([]string{
	"1", "2", "3", "4", "5", "6",
	"9", "10", "11", "12", "13", "14",
})

func buildNickStyles(colors []string) []lipgloss.Style {
	styles := make([]lipgloss.Style, len(colors))
	for i, c := range colors {
		styles[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(c))
	}
	return styles
}

// SetNickColors rebuilds the nick color palette from the given color strings.
func SetNickColors(colors []string) {
	if len(colors) == 0 {
		return
	}
	nickStyles = buildNickStyles(colors)
}

// NickColor returns a consistent lipgloss style for a nickname.
func NickColor(nick string) lipgloss.Style {
	h := 0
	for _, c := range nick {
		h = (h*31 + int(c)) & 0x7fffffff
	}
	return nickStyles[h%len(nickStyles)]
}
