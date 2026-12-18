package workbench

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/cmdhistory"
)

func TestHistoryPanelListsRunsAndFiltersByHost(t *testing.T) {
	state, _ := panelState(t, nil)
	state.options.HistoryPath = filepath.Join(t.TempDir(), "history.db")
	state.history.on = true
	session := &state.sessions[0]
	hostKey := historyKey(session)

	state.recordHistoryExecution(session, "ls -la", 0, false)
	state.recordHistoryExecution(session, "git status", 0, false)
	store := state.historyStore()
	if store == nil {
		t.Fatal("history store was not opened")
	}
	if err := store.RecordExecution(cmdhistory.Execution{
		ID: "other-host-run", Host: "other-host", Command: "uptime", At: time.Now().Add(time.Second),
	}); err != nil {
		t.Fatal(err)
	}

	state.toggleHistoryPanel()
	if !state.history.panel.open {
		t.Fatal("toggle did not open the history panel")
	}
	if !state.historyPanelVisible() {
		t.Fatal("history panel is not docked beside the terminal page")
	}
	if len(state.history.panel.entries) != 3 {
		t.Fatalf("panel entries = %d, want 3", len(state.history.panel.entries))
	}

	canvas, texts := paintedTexts(state)
	if !contains(texts, "ls -la") || !contains(texts, "git status") {
		t.Fatalf("history rows are not painted: %v", texts)
	}
	searchHit := false
	for _, hit := range canvas.Hits() {
		if hit.ID == hitHistoryPanelSearch {
			searchHit = true
			break
		}
	}
	if !searchHit {
		t.Fatal("history panel search box hit target not found")
	}

	state.history.panel.all = false
	state.history.panel.rankKey = ""
	state.rankHistoryPanel()
	if len(state.history.panel.ranked) != 2 {
		t.Fatalf("this-host rows = %d, want 2", len(state.history.panel.ranked))
	}
	for _, index := range state.history.panel.ranked {
		if state.history.panel.entries[index].Host != hostKey {
			t.Fatalf("this-host scope kept host %q, want %q", state.history.panel.entries[index].Host, hostKey)
		}
	}

	state.history.panel.all = true
	state.history.panel.rankKey = ""
	state.rankHistoryPanel()
	if len(state.history.panel.ranked) != 3 {
		t.Fatalf("all-host rows = %d, want 3", len(state.history.panel.ranked))
	}

	state.toggleHistoryPanel()
	if state.history.panel.open {
		t.Fatal("toggle did not close the history panel")
	}
}

func TestHistoryPanelRevealReportsMissingPosition(t *testing.T) {
	state, _ := panelState(t, nil)
	state.options.HistoryPath = filepath.Join(t.TempDir(), "history.db")
	state.history.on = true
	session := &state.sessions[0]

	state.recordHistoryExecution(session, "echo hi", 0, false)
	execution := state.history.panel.entries
	if len(execution) != 0 {
		t.Fatalf("closed panel should not cache rows, got %d", len(execution))
	}
	state.loadHistoryPanel()
	if len(state.history.panel.entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(state.history.panel.entries))
	}
	run := state.history.panel.entries[0]
	state.revealHistoryExecution(run)
	if state.status != state.messages.History.StatusNoPosition {
		t.Fatalf("status = %q, want %q", state.status, state.messages.History.StatusNoPosition)
	}

	// A run with an anchor whose session has closed reports the session, not a
	// position, and does not panic.
	state.history.anchors = map[string]historyAnchor{run.ID: {owner: state, sessionID: 9999, logical: 1}}
	state.revealHistoryExecution(run)
	if state.status != state.messages.History.StatusSessionClosed {
		t.Fatalf("status = %q, want %q", state.status, state.messages.History.StatusSessionClosed)
	}
}

func TestHistoryPanelClickRevealsAndDoubleClickRuns(t *testing.T) {
	state, shell := panelState(t, nil)
	state.options.HistoryPath = filepath.Join(t.TempDir(), "history.db")
	state.history.on = true
	session := &state.sessions[0]
	state.recordHistoryExecution(session, "echo hi", 0, false)
	state.toggleHistoryPanel()

	canvas, _ := paintedTexts(state)
	scope := state.history.panel.rowScope
	rowID := gfx.ID{}
	for _, hit := range canvas.Hits() {
		if !hit.IsLabel && scope != 0 && hit.ID.Scope() == scope {
			rowID = hit.ID
			break
		}
	}
	if rowID.IsZero() {
		t.Fatal("history row hit target not found")
	}

	// A single click on a run with no live position reports that instead of
	// switching anywhere.
	var click gfx.Canvas
	click.BeginEventPass(rowID, gfx.ClickInfo{Clicks: 1})
	state.Paint(&click, gfx.Size{Width: 1400, Height: 900})
	click.EndEventPass()
	click.RunAfterPaint()
	if state.status != state.messages.History.StatusNoPosition {
		t.Fatalf("single click status = %q, want %q", state.status, state.messages.History.StatusNoPosition)
	}

	// A double click sends the command to the active terminal and presses Enter.
	var double gfx.Canvas
	double.BeginEventPass(rowID, gfx.ClickInfo{Clicks: 2})
	state.Paint(&double, gfx.Size{Width: 1400, Height: 900})
	double.EndEventPass()
	double.RunAfterPaint()
	if got := shell.typed(); !strings.Contains(got, "echo hi\r") {
		t.Fatalf("double click sent %q to the shell, want echo hi with Enter", got)
	}
}
