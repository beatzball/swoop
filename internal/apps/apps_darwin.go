//go:build darwin

package apps

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/beatzball/swoop/internal/protocol"
)

// RevealTitle is the menu label for "reveal", named for the file manager
// it opens.
const RevealTitle = "Reveal in Finder"

// dirs are the places macOS keeps launchable applications. Each is read one
// level deep and never recursed: an app bundle holds helper .app bundles
// inside it, and those must not show up as results. Utilities is listed on
// its own for the same reason. "~" is the user's home.
var dirs = []string{
	"/Applications",
	"/Applications/Utilities",
	"/System/Applications",
	"/System/Applications/Utilities",
	"~/Applications",
}

// finderApp is Finder. It is not in any of dirs: it lives in
// CoreServices with the parts of macOS nobody opens by hand, so that
// folder is not read, and Finder is named on its own.
const finderApp = "/System/Library/CoreServices/Finder.app"

// outside are applications outside dirs, listed by path. One that is not
// there is left out.
var outside = []string{finderApp}

// words are second words an app is found by, by its name, shown dim after
// it. "Files" is what other systems call their file manager.
var words = map[string]string{
	"Finder": "files",
}

func list() ([]protocol.Item, error) {
	home, _ := os.UserHomeDir()
	expanded := make([]string, len(dirs))
	for i, dir := range dirs {
		// The real path, for reading and for the id.
		if strings.HasPrefix(dir, "~") {
			dir = home + dir[1:]
		}
		expanded[i] = dir
	}
	return listIn(expanded, outside), nil
}

// listIn lists the .app bundles one level down in each of dirs, then each
// of extra that exists.
func listIn(dirs, extra []string) []protocol.Item {
	var paths []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			// A missing directory is normal: ~/Applications often does not
			// exist. Anything else (permissions) is also not worth failing
			// the whole list for; the other directories still count.
			continue
		}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".app") {
				paths = append(paths, filepath.Join(dir, e.Name()))
			}
		}
	}
	for _, path := range extra {
		if _, err := os.Stat(path); err == nil {
			paths = append(paths, path)
		}
	}
	items := make([]protocol.Item, 0, len(paths))
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".app")
		items = append(items, protocol.Item{
			// The bundle path is the id: stable, unique, and exactly
			// what `open` needs. swoop-run gets it back untouched.
			ID:    path,
			Kind:  Kind,
			Icon:  Icon,
			Title: withWord(name, words[name]),
			// No subtitle: the folder is in the preview, where it is
			// read once, not on every row, where it was noise.
		})
	}
	return items
}
