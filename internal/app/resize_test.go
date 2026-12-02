package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/duskoide/shiori/internal/layout"
)

func TestResizeModeSinglePaneNoOp(t *testing.T) {
	a, _ := uxApp(t)
	tt := uxTester(a)
	tab := a.tab()
	p1 := a.pane()
	tab.Root = p1
	a.setFocus(tab, p1.ID)
	settle(tt)

	tt.Key(ui.Ctrl, ui.KeyB)
	settle(tt)
	tt.TypeKey(0, ui.KeyR, "r")
	settle(tt)
	a.runPosted()
	settle(tt)

	if a.resizing() || tt.HasText("RESIZE") {
		t.Fatal("resize mode entered with a single pane")
	}
}

func TestResizeModeHorizontalAndExit(t *testing.T) {
	a, _ := uxApp(t)
	tt := uxTester(a)
	tab := a.tab()
	p1 := a.pane()
	tab.Root = p1
	p2, err := tab.Split(p1.ID, layout.Right, "t2")
	if err != nil {
		t.Fatal(err)
	}
	a.setFocus(tab, p1.ID)
	settle(tt)

	tt.Key(ui.Ctrl, ui.KeyB)
	settle(tt)
	tt.TypeKey(0, ui.KeyR, "r")
	settle(tt)
	a.runPosted()
	settle(tt)

	if !a.resizing() {
		t.Fatal("prefix+r did not enter resize mode")
	}
	if !tt.HasText("RESIZE") || tt.HasText("NORMAL") {
		t.Fatalf("resize mode chip not shown: %q", tt.Texts())
	}
	if !tt.Focused("Resize mode") {
		t.Fatal("resize mode does not hold focus")
	}
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.Contains(s, "← → resize") && !strings.Contains(s, "↑ ↓") }) {
		t.Errorf("unexpected resize hint: %q", tt.Texts())
	}

	// Right grows p1, shrinks p2.
	w1Before := *p1.Size.Weight
	tt.Key(0, ui.KeyRight)
	settle(tt)
	a.runPosted()
	if *p1.Size.Weight <= w1Before || *p2.Size.Weight >= w1Before {
		t.Fatalf("Right did not grow p1: p1=%v p2=%v", *p1.Size.Weight, *p2.Size.Weight)
	}
	if !a.resizing() {
		t.Fatal("resize mode exited after arrow key")
	}

	// Up is a no-op when only horizontal split exists.
	w1 := *p1.Size.Weight
	tt.Key(0, ui.KeyUp)
	settle(tt)
	a.runPosted()
	if *p1.Size.Weight != w1 {
		t.Fatalf("Up changed weight in horizontal-only tab: got %v want %v", *p1.Size.Weight, w1)
	}

	// Left shrinks p1 back.
	tt.Key(0, ui.KeyLeft)
	settle(tt)
	a.runPosted()
	if *p1.Size.Weight >= w1 {
		t.Fatalf("Left did not shrink p1: got %v, was %v", *p1.Size.Weight, w1)
	}

	// Escape exits resize mode and returns focus to the pane.
	a.focusReq = ""
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if a.resizing() || !tt.HasText("NORMAL") {
		t.Fatalf("Escape did not exit resize mode: resizing=%v texts=%q", a.resizing(), tt.Texts())
	}
	if a.focusReq != p1.ID {
		t.Fatalf("focusReq = %q, want %q", a.focusReq, p1.ID)
	}
}

func TestResizeModeVerticalAndEnterExit(t *testing.T) {
	a, _ := uxApp(t)
	tt := uxTester(a)
	tab := a.tab()
	p1 := a.pane()
	tab.Root = p1
	p2, err := tab.Split(p1.ID, layout.Down, "t2")
	if err != nil {
		t.Fatal(err)
	}
	a.setFocus(tab, p1.ID)
	settle(tt)

	tt.Key(ui.Ctrl, ui.KeyB)
	settle(tt)
	tt.TypeKey(0, ui.KeyR, "r")
	settle(tt)
	a.runPosted()
	settle(tt)

	if !a.resizing() {
		t.Fatal("prefix+r did not enter resize mode")
	}
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.Contains(s, "↑ ↓ resize") && !strings.Contains(s, "← →") }) {
		t.Errorf("unexpected vertical resize hint: %q", tt.Texts())
	}

	w1Before := *p1.Size.Weight
	tt.Key(0, ui.KeyDown)
	settle(tt)
	a.runPosted()
	if *p1.Size.Weight <= w1Before || *p2.Size.Weight >= w1Before {
		t.Fatalf("Down did not grow p1: p1=%v p2=%v", *p1.Size.Weight, *p2.Size.Weight)
	}

	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if a.resizing() {
		t.Fatal("Enter did not exit resize mode")
	}
}

func TestResizeModeClickAwayExits(t *testing.T) {
	a, _ := uxApp(t)
	tt := uxTester(a)
	tab := a.tab()
	p1 := a.pane()
	if _, err := tab.Split(p1.ID, layout.Right, "t2"); err != nil {
		t.Fatal(err)
	}
	a.setFocus(tab, p1.ID)
	settle(tt)

	tt.Key(ui.Ctrl, ui.KeyB)
	settle(tt)
	tt.TypeKey(0, ui.KeyR, "r")
	settle(tt)
	a.runPosted()
	settle(tt)

	if !tt.Focused("Resize mode") {
		t.Fatal("resize mode does not hold focus")
	}
	mustClick(t, tt, "Settings")
	settle(tt)
	if a.resizing() {
		t.Fatal("click away did not exit resize mode")
	}
}
