//go:build linux

package apps

import (
	"path/filepath"
	"slices"
	"testing"
)

// The owner's rule on Linux: "files" and "nautilus" both find Files, the
// app GNOME ships as org.gnome.Nautilus.desktop.
func TestListFindsFilesByNautilus(t *testing.T) {
	root := t.TempDir()
	system := filepath.Join(root, "share", "applications")
	writeDesktop(t, system, "org.gnome.Nautilus.desktop",
		"[Desktop Entry]\nType=Application\nName=Files\nExec=nautilus --new-window %U\nKeywords=folder;manager;explore;disk;filesystem;nautilus;\n")
	writeDesktop(t, system, "firefox.desktop",
		"[Desktop Entry]\nType=Application\nName=Firefox\nExec=firefox %u\n")
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "share"))

	items, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"files", "nautilus"} {
		if got, want := found(items, q), []string{"Files nautilus"}; !slices.Equal(got, want) {
			t.Errorf("%q finds %q, want %q", q, got, want)
		}
	}
}
