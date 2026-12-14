//go:build darwin

package apps

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func makeApp(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name+".app")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// The owner's rule on macOS: "files" and "finder" both find Finder, which
// lives outside the applications folders; "nautilus" is a Linux name and
// finds nothing.
func TestListFindsFinderByFiles(t *testing.T) {
	root := t.TempDir()
	apps := filepath.Join(root, "Applications")
	makeApp(t, apps, "Safari")
	makeApp(t, apps, "Notes")
	finder := makeApp(t, filepath.Join(root, "CoreServices"), "Finder")
	missing := filepath.Join(root, "nowhere", "Gone.app")

	items := listIn([]string{apps, filepath.Join(root, "nowhere")}, []string{finder, missing})
	for _, q := range []string{"files", "finder"} {
		if got, want := found(items, q), []string{"Finder files"}; !slices.Equal(got, want) {
			t.Errorf("%q finds %q, want %q", q, got, want)
		}
	}
	if got := found(items, "nautilus"); len(got) != 0 {
		t.Errorf(`"nautilus" finds %q, want nothing`, got)
	}
	for _, it := range items {
		if it.Title == "Finder \x1b[2mfiles\x1b[22m" && it.ID != finder {
			t.Errorf("Finder's id is %q, want %q", it.ID, finder)
		}
	}
}

// The real list has Finder in it: it is not in /Applications, so it is
// named on its own.
func TestListHasFinder(t *testing.T) {
	if _, err := os.Stat(finderApp); err != nil {
		t.Skip("no Finder on this machine")
	}
	items, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if got := found(items, "files"); !slices.Contains(got, "Finder files") {
		t.Errorf(`"files" finds %q, want Finder among them`, got)
	}
}
