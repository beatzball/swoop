package apps

import (
	"regexp"
	"testing"

	"github.com/beatzball/swoop/internal/match"
	"github.com/beatzball/swoop/internal/protocol"
)

// sgr is an ANSI colour escape. fzf, run with --ansi, matches the text a
// row shows, with these taken out, so found takes them out too.
var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

// found is the titles, as shown, of the rows that typing query finds at
// the root. Only the title is matched there, as fzf's --nth 1 does.
func found(items []protocol.Item, query string) []string {
	var titles []string
	q := match.New(query)
	for _, it := range items {
		shown := sgr.ReplaceAllString(it.Title, "")
		if _, ok := q.Score(shown); ok {
			titles = append(titles, shown)
		}
	}
	return titles
}

func TestWithWord(t *testing.T) {
	for _, c := range []struct{ title, word, want string }{
		{"Files", "nautilus", "Files \x1b[2mnautilus\x1b[22m"},
		{"Finder", "files", "Finder \x1b[2mfiles\x1b[22m"},
		// Already in the name, in any case or spacing: nothing to add.
		{"Firefox", "firefox", "Firefox"},
		{"Text Editor", "texteditor", "Text Editor"},
		{"Google Chrome", "google-chrome", "Google Chrome"},
		{"Editor", "", "Editor"},
	} {
		if got := withWord(c.title, c.word); got != c.want {
			t.Errorf("withWord(%q, %q) = %q, want %q", c.title, c.word, got, c.want)
		}
	}
}
