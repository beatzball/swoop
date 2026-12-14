package main

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

// Hyprland's side of the rows: what "hyprctl -j" prints, read into the
// Rect and Display of geometry.go, and the dispatchers that move a window.
// Like geometry.go it makes no call, so it is tested on every OS;
// window_linux.go runs hyprctl. The dispatchers are the Lua form of
// Hyprland 0.55 and newer, tried on 0.57.

// hyprWorkspace is a window's workspace, or the one a monitor shows. A
// special workspace, where a window is hidden or minimized, has an id below
// zero. A dispatcher names a workspace by its name.
type hyprWorkspace struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// hyprClient is a window as "hyprctl -j clients" prints it. Only the
// fields read here are listed. At and Size are in layout points, the same
// space as the monitors' X and Y.
type hyprClient struct {
	Address   string        `json:"address"`
	At        [2]float64    `json:"at"`
	Size      [2]float64    `json:"size"`
	Workspace hyprWorkspace `json:"workspace"`
	Monitor   int           `json:"monitor"`
	Floating  bool          `json:"floating"`
	Mapped    bool          `json:"mapped"`
	Hidden    bool          `json:"hidden"`
	PID       int           `json:"pid"`
	Class     string        `json:"class"`
	Title     string        `json:"title"`
	// FocusHistoryID is 0 for the window with focus, 1 for the one before,
	// and so on; -1 for one that never had focus.
	FocusHistoryID int `json:"focusHistoryID"`
}

func (c hyprClient) frame() Rect {
	return Rect{c.At[0], c.At[1], c.Size[0], c.Size[1]}
}

// hyprMonitor is a monitor as "hyprctl -j monitors" prints it. Width and
// Height are in pixels, before the monitor is turned; X, Y and Reserved
// are in layout points, which are pixels divided by the scale.
type hyprMonitor struct {
	ID              int           `json:"id"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	Scale           float64       `json:"scale"`
	X               int           `json:"x"`
	Y               int           `json:"y"`
	Transform       int           `json:"transform"`
	Reserved        [4]int        `json:"reserved"` // left, top, right, bottom: the bar
	ActiveWorkspace hyprWorkspace `json:"activeWorkspace"`
}

// hyprDisplays is the monitors as Displays, in the order hyprctl lists
// them. The visible part leaves out the space a bar reserves.
func hyprDisplays(ms []hyprMonitor) []Display {
	ds := make([]Display, 0, len(ms))
	for _, m := range ms {
		scale := m.Scale
		if scale <= 0 {
			scale = 1
		}
		w := math.Round(float64(m.Width) / scale)
		h := math.Round(float64(m.Height) / scale)
		// Transforms 1, 3, 5 and 7 turn the monitor a quarter turn, so its
		// width on the desktop is its height in pixels.
		if m.Transform%2 == 1 {
			w, h = h, w
		}
		left, top := float64(m.Reserved[0]), float64(m.Reserved[1])
		right, bottom := float64(m.Reserved[2]), float64(m.Reserved[3])
		x, y := float64(m.X), float64(m.Y)
		ds = append(ds, Display{
			Frame:   Rect{x, y, w, h},
			Visible: Rect{x + left, y + top, w - left - right, h - top - bottom},
		})
	}
	return ds
}

// hyprAddress is the form of a window address. Only this form goes into a
// dispatcher, which is Lua.
var hyprAddress = regexp.MustCompile(`^0x[0-9a-fA-F]+$`)

// hyprTarget is the window a row moves: the one with focus, unless that is
// the launcher's own panel, and then the one focused before it. On
// Hyprland a panel that runs the launcher takes focus while it is open,
// where the macOS panel does not. ours says if a process is the panel's:
// this one or one that started it. window_linux.go asks that only when
// the launcher runs in a panel of its own; run in a terminal, that
// terminal is the window to move, as on macOS. Only the window with focus
// is passed over, since one terminal process may show other windows too.
//
// A window out of sight never moves: one hidden, not mapped, never
// focused, or on a special workspace.
func hyprTarget(clients []hyprClient, ours func(pid int) bool) (hyprClient, error) {
	var seen []hyprClient
	for _, c := range clients {
		if c.Mapped && !c.Hidden && c.FocusHistoryID >= 0 && c.Workspace.ID >= 0 {
			seen = append(seen, c)
		}
	}
	slices.SortFunc(seen, func(a, b hyprClient) int { return cmp.Compare(a.FocusHistoryID, b.FocusHistoryID) })
	if len(seen) > 0 && seen[0].FocusHistoryID == 0 && ours(seen[0].PID) {
		seen = seen[1:]
	}
	if len(seen) == 0 {
		return hyprClient{}, errors.New("no window to move")
	}
	c := seen[0]
	if !hyprAddress.MatchString(c.Address) {
		return hyprClient{}, fmt.Errorf("hyprctl gave a window address in an unknown form: %q", c.Address)
	}
	return c, nil
}

// hyprMove is the dispatchers that give a window the frame to, on the
// monitors ms. The size is set first, so that the window ends at the exact
// position. Hyprland sizes and places only a floating window this way; a
// tiled one has its place from the layout.
//
// A window belongs to a workspace, not to the place it is drawn. When the
// frame is on another monitor (Next and Previous Display), the window first
// goes to the workspace that monitor shows, with focus left where it is.
// Placed there alone, it would stay on its old workspace, and vanish when
// its old monitor shows another.
func hyprMove(c hyprClient, to Rect, ms []hyprMonitor) ([]string, error) {
	if !c.Floating {
		return nil, errors.New("the window is tiled: only a floating window can be moved")
	}
	window := "window = " + luaString("address:"+c.Address)
	var out []string
	if i := displayOf(to, hyprDisplays(ms)); i >= 0 && ms[i].ID != c.Monitor {
		out = append(out, "hl.dsp.window.move({ "+window+", workspace = "+luaString(ms[i].ActiveWorkspace.Name)+", follow = false })")
	}
	// Whole points: a dispatcher takes no fraction.
	n := func(v float64) int { return int(math.Round(v)) }
	return append(out,
		fmt.Sprintf("hl.dsp.window.resize({ %s, x = %d, y = %d })", window, n(to.W), n(to.H)),
		fmt.Sprintf("hl.dsp.window.move({ %s, x = %d, y = %d })", window, n(to.X), n(to.Y)),
	), nil
}

// luaString writes s as a Lua string literal.
func luaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 0x20 || c == 0x7f:
			// Three digits, so that a digit after it is not read as part of it.
			fmt.Fprintf(&b, `\%03d`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
