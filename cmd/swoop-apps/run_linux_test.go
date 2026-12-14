//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An app the row opens must not share the launcher's session: the
// launcher's terminal closes once the row has run, and every process in
// its session is hung up with it. Some apps (Chromium browsers) quit on
// that. A process that starts a session leads it, so its session id is its
// own process id.
func TestOpenStartsGioInASessionOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "session")
	// A fake gio that writes its process id and its session id, the sixth
	// field of /proc/<pid>/stat.
	gio := "#!/bin/sh\nread -r _ _ _ _ _ sid _ < /proc/$$/stat\necho \"$$ $sid\" > " + out + "\n"
	if err := os.WriteFile(filepath.Join(dir, "gio"), []byte(gio), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := run(filepath.Join(dir, "app.desktop"), "open"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	ids := strings.Fields(string(data))
	if len(ids) != 2 || ids[0] != ids[1] {
		t.Errorf("gio ran with process id and session id %q, want the two the same: a session of its own", data)
	}
}
