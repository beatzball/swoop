// Package apps finds the applications a user can launch, for swoop-apps,
// the tool behind the apps extension. It answers in the contract's terms:
// a list of protocol items. The per-OS part lives behind build tags in the files next
// to this one, so this file has no idea what an ".app" is.
package apps

import (
	"sort"
	"strings"
	"unicode"

	"github.com/beatzball/swoop/internal/protocol"
)

// Kind is the protocol kind every item from this source carries.
const Kind = "app"

// Icon is the glyph shown on every app row until per-app icons exist. It is
// a Nerd Font codepoint (nf-fa-rocket), which libghostty draws from its
// bundled fallback font with nothing installed. See the "Design: icons,
// emoji, and images" issue for why rows get a glyph and not a picture.
const Icon = ""

// List returns every launchable application, sorted by title without regard
// to case, so "iTerm" does not sink below "Zoom".
func List() ([]protocol.Item, error) {
	items, err := list()
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	return items, nil
}

// withWord gives an app's title a second word it is found by, shown dim
// after the name: "Files nautilus", "Finder files". At the root fzf
// matches the title only, and it cannot match a word it does not show
// (its --nth reads the shown line), so the word is in the title, dim, as
// the contract lets a title carry colour. A word the name already holds,
// in any case and with or without its spaces and dashes, adds nothing and
// is left out: "Firefox" stays "Firefox".
func withWord(title, word string) string {
	if word == "" || strings.Contains(letters(title), letters(word)) {
		return title
	}
	return title + " \x1b[2m" + word + "\x1b[22m"
}

// letters is s in lower case with only its letters and digits, so "Text
// Editor" holds "texteditor" and "Google Chrome" holds "google-chrome".
func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
