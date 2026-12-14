//go:build linux

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// On Linux the rows work under Hyprland, through hyprctl; hyprland.go
// holds what it reads and the dispatchers. Other Wayland compositors and
// X11 (through wmctrl) come with their frames, and until then say so.
var errNotHere = errors.New("not implemented on this OS yet")

// hyprland says if this runs under Hyprland, which sets the variable for
// every process it starts. hyprctl finds the compositor by it.
func hyprland() bool { return os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" }

type Window struct {
	App, Title string
	Frame      Rect
	client     hyprClient
}

// trusted is true: Hyprland needs no permission to move a window.
func trusted() bool { return true }

func askTrust() error { return nil }

func focused() (Window, error) {
	if !hyprland() {
		return Window{}, errNotHere
	}
	var clients []hyprClient
	if err := hyprQuery("clients", &clients); err != nil {
		return Window{}, err
	}
	c, err := hyprTarget(clients, panelPIDs())
	if err != nil {
		return Window{}, err
	}
	return Window{App: c.Class, Title: c.Title, Frame: c.frame(), client: c}, nil
}

func displays() ([]Display, error) {
	if !hyprland() {
		return nil, errNotHere
	}
	var ms []hyprMonitor
	if err := hyprQuery("monitors", &ms); err != nil {
		return nil, err
	}
	return hyprDisplays(ms), nil
}

// move runs each dispatcher, even after one fails. hyprctl prints "ok", or
// the error.
func move(w Window, r Rect) error {
	if !hyprland() {
		return errNotHere
	}
	var ms []hyprMonitor
	if err := hyprQuery("monitors", &ms); err != nil {
		return err
	}
	dispatchers, err := hyprMove(w.client, r, ms)
	if err != nil {
		return err
	}
	var errs []error
	for _, lua := range dispatchers {
		out, err := exec.Command("hyprctl", "dispatch", lua).Output()
		if err == nil && strings.TrimSpace(string(out)) != "ok" {
			err = fmt.Errorf("hyprctl dispatch %s: %s", lua, strings.TrimSpace(string(out)))
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// hyprQuery reads the JSON that "hyprctl -j <what>" prints.
func hyprQuery(what string, v any) error {
	out, err := exec.Command("hyprctl", "-j", what).Output()
	if err != nil {
		return fmt.Errorf("hyprctl -j %s: %w", what, err)
	}
	if err := json.Unmarshal(out, v); err != nil {
		return fmt.Errorf("hyprctl -j %s: %w", what, err)
	}
	return nil
}

// panelPIDs says if a process is the launcher's own panel's. A panel that
// runs the launcher says so with SWOOP_SHELL, as the macOS frame does; in
// a plain terminal no process is, and that terminal is the window to move.
func panelPIDs() func(pid int) bool {
	if os.Getenv("SWOOP_SHELL") == "" {
		return func(int) bool { return false }
	}
	return ourPIDs()
}

// ourPIDs says if a process is this one or one that started it, up to
// the first process, whose parent is 0: the terminal the launcher runs in
// is one of them. The parent of each is the fourth field of
// /proc/<pid>/stat, after the command's name in parentheses, which may
// itself hold spaces.
func ourPIDs() func(pid int) bool {
	ours := map[int]bool{}
	for pid := os.Getpid(); pid > 0 && !ours[pid]; {
		ours[pid] = true
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			break
		}
		i := strings.LastIndexByte(string(stat), ')')
		if i < 0 {
			break
		}
		fields := strings.Fields(string(stat[i+1:]))
		if len(fields) < 2 {
			break
		}
		if pid, err = strconv.Atoi(fields[1]); err != nil {
			break
		}
	}
	return func(pid int) bool { return ours[pid] }
}
