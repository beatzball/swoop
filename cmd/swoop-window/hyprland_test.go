package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The monitors as "hyprctl -j monitors" prints them: a 2880×1800 laptop
// panel at scale 2 with a 32-point bar on top, and a 1920×1080 display
// turned on its side (transform 1) to its right, at scale 1, with no bar.
// Each shows a workspace of its own.
const hyprMonitorsJSON = `[
	{"id": 0, "name": "eDP-1", "width": 2880, "height": 1800, "scale": 2.0,
	 "x": 0, "y": 0, "transform": 0, "reserved": [0, 32, 0, 0], "focused": true,
	 "activeWorkspace": {"id": 1, "name": "1"}},
	{"id": 1, "name": "DP-1", "width": 1920, "height": 1080, "scale": 1.0,
	 "x": 1440, "y": 0, "transform": 1, "reserved": [0, 0, 0, 0], "focused": false,
	 "activeWorkspace": {"id": 2, "name": "2"}}
]`

func hyprMonitors(t *testing.T) []hyprMonitor {
	t.Helper()
	var ms []hyprMonitor
	if err := json.Unmarshal([]byte(hyprMonitorsJSON), &ms); err != nil {
		t.Fatal(err)
	}
	return ms
}

func TestHyprDisplaysAreInLayoutPointsWithoutTheBar(t *testing.T) {
	ms := hyprMonitors(t)
	want := []Display{
		{Frame: Rect{0, 0, 1440, 900}, Visible: Rect{0, 32, 1440, 868}},
		// Turned on its side, so taller than wide.
		{Frame: Rect{1440, 0, 1080, 1920}, Visible: Rect{1440, 0, 1080, 1920}},
	}
	if got := hyprDisplays(ms); !reflect.DeepEqual(got, want) {
		t.Errorf("hyprDisplays:\n got %v\nwant %v", got, want)
	}
}

// clients is a desktop as "hyprctl -j clients" prints it. The launcher's
// own window (pid 100) has focus, as it does while a row runs; the app the
// person came from is the one focused before it.
var clients = []hyprClient{
	{Address: "0x1", PID: 100, Class: "com.example.launcher", Title: "swoop", At: [2]float64{400, 240}, Size: [2]float64{640, 420}, Floating: true, Mapped: true, FocusHistoryID: 0},
	{Address: "0x2", PID: 200, Class: "org.gnome.Nautilus", Title: "Home", At: [2]float64{10, 50}, Size: [2]float64{700, 500}, Floating: true, Mapped: true, FocusHistoryID: 2},
	{Address: "0x3", PID: 300, Class: "vivaldi-stable", Title: "Start", At: [2]float64{100, 100}, Size: [2]float64{800, 600}, Floating: true, Mapped: true, FocusHistoryID: 1},
}

// launcherPID says which processes are the launcher's own: this process and
// the ones that started it.
func launcherPID(pid int) bool { return pid == 100 }

func TestHyprTargetIsTheWindowBeforeTheLauncher(t *testing.T) {
	got, err := hyprTarget(clients, launcherPID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != "0x3" {
		t.Errorf("hyprTarget = %s (%s), want 0x3, the window focused before the launcher's", got.Address, got.Class)
	}
}

// Run from a terminal that is not the launcher's, the window with focus is
// the one to move.
func TestHyprTargetIsTheFocusedWindowWhenItIsNotTheLaunchers(t *testing.T) {
	got, err := hyprTarget(clients, func(int) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != "0x1" {
		t.Errorf("hyprTarget = %s, want 0x1, the focused window", got.Address)
	}
}

// Only the launcher's window with focus is passed over: another window of
// the same terminal program, which may share its process, can still move.
func TestHyprTargetPassesOverOnlyTheFocusedLauncherWindow(t *testing.T) {
	cs := []hyprClient{
		{Address: "0x1", PID: 100, Floating: true, Mapped: true, FocusHistoryID: 0},
		{Address: "0x4", PID: 100, Floating: true, Mapped: true, FocusHistoryID: 1},
	}
	got, err := hyprTarget(cs, launcherPID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != "0x4" {
		t.Errorf("hyprTarget = %s, want 0x4", got.Address)
	}
}

// A window that is out of sight is never the one a row moves: one on a
// special workspace (hidden or minimized; their ids are below zero), one
// that is hidden or not mapped, and one that never had focus.
func TestHyprTargetPassesOverWindowsOutOfSight(t *testing.T) {
	cs := []hyprClient{
		{Address: "0x1", PID: 100, Mapped: true, FocusHistoryID: 0},
		{Address: "0x5", PID: 500, Mapped: true, FocusHistoryID: 1, Workspace: hyprWorkspace{ID: -98}},
		{Address: "0x6", PID: 600, Mapped: true, Hidden: true, FocusHistoryID: 2},
		{Address: "0x7", PID: 700, Mapped: false, FocusHistoryID: 3},
		{Address: "0x8", PID: 800, Mapped: true, FocusHistoryID: -1},
		{Address: "0x9", PID: 900, Mapped: true, FocusHistoryID: 4, Workspace: hyprWorkspace{ID: 2}},
	}
	got, err := hyprTarget(cs, launcherPID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != "0x9" {
		t.Errorf("hyprTarget = %s, want 0x9", got.Address)
	}
}

func TestHyprTargetWithNoOtherWindow(t *testing.T) {
	if _, err := hyprTarget(clients[:1], launcherPID); err == nil {
		t.Error("hyprTarget with only the launcher's window: no error, want one")
	}
	if _, err := hyprTarget(nil, launcherPID); err == nil {
		t.Error("hyprTarget with no window: no error, want one")
	}
}

// An address goes into a Lua string, so only the form hyprctl prints is
// taken.
func TestHyprTargetRefusesAnAddressInAnotherForm(t *testing.T) {
	cs := []hyprClient{{Address: `0x1"}) os.exit() --`, Mapped: true}}
	if _, err := hyprTarget(cs, launcherPID); err == nil {
		t.Error("hyprTarget took an address that is not hex")
	}
}

// The size is set first, so the window ends at the exact position: a move
// first could be pushed back by a window too large for the place.
func TestHyprMoveSizesThenMoves(t *testing.T) {
	got, err := hyprMove(clients[2], Rect{0, 32, 720, 868}, hyprMonitors(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`hl.dsp.window.resize({ window = "address:0x3", x = 720, y = 868 })`,
		`hl.dsp.window.move({ window = "address:0x3", x = 0, y = 32 })`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hyprMove:\n got %q\nwant %q", got, want)
	}
}

func TestHyprMoveRefusesATiledWindow(t *testing.T) {
	tiled := clients[2]
	tiled.Floating = false
	_, err := hyprMove(tiled, Rect{0, 32, 720, 868}, hyprMonitors(t))
	if err == nil || !strings.Contains(err.Error(), "float") {
		t.Errorf("hyprMove of a tiled window: %v, want an error that says it must float", err)
	}
}

// A frame on another monitor takes the window to the workspace that
// monitor shows first. Its place alone would leave it on the workspace it
// was on, which the first monitor hides when it shows another.
func TestHyprMoveToAnotherDisplayTakesTheWindowToItsWorkspace(t *testing.T) {
	c := clients[2]
	c.Workspace, c.Monitor = hyprWorkspace{ID: 1, Name: "1"}, 0
	got, err := hyprMove(c, Rect{1440, 0, 1080, 960}, hyprMonitors(t))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`hl.dsp.window.move({ window = "address:0x3", workspace = "2", follow = false })`,
		`hl.dsp.window.resize({ window = "address:0x3", x = 1080, y = 960 })`,
		`hl.dsp.window.move({ window = "address:0x3", x = 1440, y = 0 })`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hyprMove:\n got %q\nwant %q", got, want)
	}
}

func TestHyprFrame(t *testing.T) {
	if got, want := clients[2].frame(), (Rect{100, 100, 800, 600}); got != want {
		t.Errorf("frame = %v, want %v", got, want)
	}
}
