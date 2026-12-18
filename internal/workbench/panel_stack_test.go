package workbench

import (
	"testing"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
)

func TestPanelStackDragSplitsColumnTopBottom(t *testing.T) {
	state, _ := panelState(t, nil)
	ws := state.deck.ActiveWorkspace()
	state.setPanelEdge(sidePanelMonitor, components.DockLeft)
	state.openMonitor(ws)
	state.history.panel.open = true
	state.setPanelEdge(sidePanelHistory, components.DockRight)

	plan := state.workspaceDockPlan(ws, state.viewport)
	if !plan.docked(sidePanelMonitor) || !plan.docked(sidePanelHistory) {
		t.Fatalf("monitor docked=%v history docked=%v, want both", plan.docked(sidePanelMonitor), plan.docked(sidePanelHistory))
	}
	monitor := plan.rect(sidePanelMonitor)
	center := gfx.Point{X: monitor.X + monitor.Width/2, Y: monitor.Y + monitor.Height/2}

	state.dockHandlePointer(gfx.PointerEvent{
		Kind: gfx.PointerDown, Button: gfx.PointerButtonPrimary,
		Target: panelDockHandles[sidePanelHistory], X: monitor.X + monitor.Width/2, Y: monitor.Y + 10,
	})
	state.dockHandlePointer(gfx.PointerEvent{
		Kind: gfx.PointerMove, Button: gfx.PointerButtonPrimary,
		X: center.X, Y: center.Y,
	})
	if !state.panelDockDrag.stackOver || state.panelDockDrag.stackPanel != sidePanelMonitor {
		t.Fatalf("stack preview = over %v target %v, want monitor", state.panelDockDrag.stackOver, state.panelDockDrag.stackPanel)
	}
	state.dockHandlePointer(gfx.PointerEvent{
		Kind: gfx.PointerUp, Button: gfx.PointerButtonPrimary,
		X: center.X, Y: center.Y,
	})

	partner, ok := state.panelStackPartner(sidePanelHistory)
	if !ok || partner != sidePanelMonitor {
		t.Fatalf("history partner = %v ok=%v, want monitor", partner, ok)
	}
	if got := state.panelEdge(sidePanelHistory); got != components.DockLeft {
		t.Fatalf("history edge = %v, want left", got)
	}
	plan = state.workspaceDockPlan(ws, state.viewport)
	top, bottom := plan.rect(sidePanelMonitor), plan.rect(sidePanelHistory)
	if top.X != bottom.X || top.Width != bottom.Width {
		t.Fatalf("stacked column rects differ: top=%+v bottom=%+v", top, bottom)
	}
	if top.Bottom() >= bottom.Y || plan.stackAt[sidePanelHistory].Height <= 0 {
		t.Fatalf("stacked halves do not split the column: top=%+v bottom=%+v gap=%+v", top, bottom, plan.stackAt[sidePanelHistory])
	}

	saved := state.savedPanelDocks()
	if saved.History.Stack != "monitor" || saved.Monitor.Stack != "history" {
		t.Fatalf("saved stacks = history %q monitor %q", saved.History.Stack, saved.Monitor.Stack)
	}
}

func TestPanelStackDividerResizesShares(t *testing.T) {
	state, _ := panelState(t, nil)
	ws := state.deck.ActiveWorkspace()
	state.setPanelEdge(sidePanelMonitor, components.DockLeft)
	state.openMonitor(ws)
	state.history.panel.open = true
	state.setPanelStack(sidePanelHistory, sidePanelMonitor, false)

	plan := state.workspaceDockPlan(ws, state.viewport)
	gap := plan.stackAt[sidePanelHistory]
	if gap.Height <= 0 {
		t.Fatalf("stack gap = %+v, want a horizontal divider", gap)
	}
	before := plan.rect(sidePanelMonitor).Height
	state.dockDividerPointer(gfx.PointerEvent{
		Kind: gfx.PointerDown, Button: gfx.PointerButtonPrimary,
		Target: hitDockStackDivider.At(int(sidePanelHistory)), X: gap.X + gap.Width/2, Y: gap.Y + gap.Height/2, Viewport: state.viewport,
	})
	state.dockDividerPointer(gfx.PointerEvent{
		Kind: gfx.PointerMove, Button: gfx.PointerButtonPrimary,
		X: gap.X + gap.Width/2, Y: gap.Y + 100, Viewport: state.viewport,
	})
	state.dockDividerPointer(gfx.PointerEvent{
		Kind: gfx.PointerUp, Button: gfx.PointerButtonPrimary,
		X: gap.X + gap.Width/2, Y: gap.Y + 100, Viewport: state.viewport,
	})
	plan = state.workspaceDockPlan(ws, state.viewport)
	after := plan.rect(sidePanelMonitor).Height
	if after <= before {
		t.Fatalf("top panel height = %v after dragging divider down, want > %v", after, before)
	}
	if partner, ok := state.panelStackPartner(sidePanelHistory); !ok || partner != sidePanelMonitor {
		t.Fatalf("stack broke after resizing: partner=%v ok=%v", partner, ok)
	}
}
