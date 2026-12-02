package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/duskoide/shiori/internal/layout"
)

const resizeStep = 0.05

// resizeMode is pane resize mode while it lasts: arrow keys adjust the
// focused pane's splits until Esc, Enter or a click away returns to normal mode.
type resizeMode struct {
	held bool
}

// resizing reports whether pane resize mode is active.
func (a *App) resizing() bool { return a.resize != nil }

func (a *App) canResizePane() (horiz, vert bool) {
	t := a.tab()
	p := a.pane()
	if t == nil || p == nil || a.zoomed[t.ID] != "" {
		return false, false
	}
	return t.CanResize(p.ID)
}

// startResize enters pane resize mode when the focused pane has at least one
// movable split in horizontal or vertical space.
func (a *App) startResize() {
	horiz, vert := a.canResizePane()
	if !horiz && !vert {
		return
	}
	a.prefix = nil
	if a.resize == nil {
		a.resize = &resizeMode{}
		a.invalidate()
	}
}

// cancelResize exits pane resize mode and returns focus to the active pane.
func (a *App) cancelResize() {
	if a.resize != nil {
		a.resize = nil
		a.focusReq = a.focus[a.activeTab[a.activeSpace]]
		a.invalidate()
	}
}

func (a *App) resizePane(dir layout.Direction) {
	t := a.tab()
	p := a.pane()
	if t == nil || p == nil || a.zoomed[t.ID] != "" {
		return
	}
	if t.Resize(p.ID, dir, resizeStep) {
		a.changed()
	}
}

// resizeShortcuts handles arrow keys and exit keys while resize mode is active.
func (a *App) resizeShortcuts(c *ui.Context) {
	horiz, vert := a.canResizePane()
	if !horiz && !vert {
		a.post(a.cancelResize)
		return
	}
	if c.Shortcut(0, ui.KeyEscape) || c.Shortcut(0, ui.KeyEnter) {
		a.cancelResize()
		return
	}
	type arrow struct {
		key ui.Key
		dir layout.Direction
		ok  bool
	}
	for _, ar := range []arrow{
		{ui.KeyLeft, layout.Left, horiz},
		{ui.KeyRight, layout.Right, horiz},
		{ui.KeyUp, layout.Up, vert},
		{ui.KeyDown, layout.Down, vert},
	} {
		if ar.ok && c.Shortcut(0, ar.key) {
			d := ar.dir
			a.post(func() { a.resizePane(d) })
			return
		}
	}
}

func (a *App) resizeChip(c *ui.Context, k *colors) {
	r := a.resize
	if r == nil {
		return
	}
	horiz, vert := a.canResizePane()
	if !horiz && !vert {
		a.resize = nil
		a.invalidate()
		return
	}
	hold := ui.Box(c.Key("resize-mode-hold")).Size(0, 0).Focusable().FocusRing(false).Label("Resize mode").AutoFocus().
		TextCaret(ui.Rect{}).
		HandleInput(func(ev ui.InputEvent) bool {
			return ev.Kind == ui.InputText && a.resize != nil
		})
	switch {
	case hold.Focused():
		r.held = true
	case r.held:
		a.resize = nil
		a.invalidate()
		return
	}
	ui.Row(c).Gap(6).Padding(1, 8).Radius(5).Background(k.accent).AlignItems(ui.Center).Shrink(0).
		Role(ui.RoleStatus).Label("Resize mode").Children(func() {
		ui.Text(c, "RESIZE").FontSize(ts(11)).FontWeight(700).TextColor(k.chrome).SingleLine()
	})
	var parts []string
	if horiz {
		parts = append(parts, "← →")
	}
	if vert {
		parts = append(parts, "↑ ↓")
	}
	hint := strings.Join(parts, " ") + " resize · Esc or Enter to exit"
	ui.Text(c, hint).FontSize(ts(11.5)).TextColor(k.muted).SingleLine().Shrink(1).MinWidth(0).Ellipsis("…")
}
