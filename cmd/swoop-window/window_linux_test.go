//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// fakeHyprctl puts a hyprctl on PATH that prints the monitors and the
// clients, says "ok" to a dispatcher, and writes each dispatcher, one a
// line, to the file it returns. The window with focus is this test's own
// process, as the launcher's window is the one with focus while a row runs.
func fakeHyprctl(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "dispatched")
	clientsJSON := `[
		{"address": "0x1", "pid": ` + strconv.Itoa(os.Getpid()) + `, "class": "com.example.launcher", "title": "swoop",
		 "at": [400, 240], "size": [640, 420], "floating": true, "mapped": true, "hidden": false,
		 "workspace": {"id": 1}, "focusHistoryID": 0},
		{"address": "0x3", "pid": 1, "class": "vivaldi-stable", "title": "Start",
		 "at": [100, 100], "size": [800, 600], "floating": true, "mapped": true, "hidden": false,
		 "workspace": {"id": 1}, "focusHistoryID": 1}
	]`
	for name, body := range map[string]string{"monitors.json": hyprMonitorsJSON, "clients.json": clientsJSON} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	script := `#!/bin/sh
case "$1 $2" in
"-j monitors") cat ` + dir + `/monitors.json ;;
"-j clients") cat ` + dir + `/clients.json ;;
dispatch*) printf '%s\n' "$2" >> ` + log + `; echo ok ;;
*) echo "unknown request: $*" >&2; exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "hyprctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	return log
}

// In a panel of its own, which says so with SWOOP_SHELL, the launcher's
// window has focus while a row runs, so the row moves the window before it.
func TestRunInAPanelMovesTheWindowBeforeTheLauncher(t *testing.T) {
	log := fakeHyprctl(t)
	t.Setenv("SWOOP_SHELL", "hyprland")
	if err := run("left-half"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	// The left half of the laptop panel: 1440×900 points, less its bar.
	want := `hl.dsp.window.resize({ window = "address:0x3", x = 720, y = 868 })
hl.dsp.window.move({ window = "address:0x3", x = 0, y = 32 })
`
	if string(data) != want {
		t.Errorf("dispatched:\n%s\nwant:\n%s", data, want)
	}
}

// Run in a terminal, the launcher's window is that terminal, and it is the
// window that moves, as on macOS.
func TestRunInATerminalMovesThatTerminal(t *testing.T) {
	log := fakeHyprctl(t)
	t.Setenv("SWOOP_SHELL", "")
	if err := run("left-half"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := `hl.dsp.window.resize({ window = "address:0x1", x = 720, y = 868 })
hl.dsp.window.move({ window = "address:0x1", x = 0, y = 32 })
`
	if string(data) != want {
		t.Errorf("dispatched:\n%s\nwant:\n%s", data, want)
	}
}

func TestFocusedUnderHyprlandNamesTheApp(t *testing.T) {
	fakeHyprctl(t)
	t.Setenv("SWOOP_SHELL", "hyprland")
	w, err := focused()
	if err != nil {
		t.Fatal(err)
	}
	if w.App != "vivaldi-stable" || w.Title != "Start" || w.Frame != (Rect{100, 100, 800, 600}) {
		t.Errorf("focused = %+v", w)
	}
}

func TestWithoutHyprlandTheRowsSayNotHere(t *testing.T) {
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	err := run("left-half")
	if !errors.Is(err, errNotHere) {
		t.Errorf("run without Hyprland: %v, want %v", err, errNotHere)
	}
}

func TestOurPIDsAreThisProcessAndItsParents(t *testing.T) {
	ours := ourPIDs()
	for _, pid := range []int{os.Getpid(), os.Getppid()} {
		if !ours(pid) {
			t.Errorf("ourPIDs does not hold %d", pid)
		}
	}
	if ours(-5) {
		t.Error("ourPIDs holds -5")
	}
}
