package main

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func keyPress(key tea.Key) tea.KeyMsg { return tea.KeyMsg(key) }

func runesMsg(s string) tea.KeyMsg {
	return tea.KeyMsg(tea.Key{Type: tea.KeyRunes, Runes: []rune(s)})
}

func testModel() Model {
	// Empty session dir — the model reads it for stats and finds nothing.
	dir, err := os.MkdirTemp("", "openpeach-tui-test")
	if err != nil {
		panic(err)
	}
	return NewModel(dir, false, false)
}

func testModelNoColor() Model {
	dir, err := os.MkdirTemp("", "openpeach-tui-test")
	if err != nil {
		panic(err)
	}
	return NewModel(dir, true, false)
}

func testModelSetup() Model {
	dir, err := os.MkdirTemp("", "openpeach-tui-test")
	if err != nil {
		panic(err)
	}
	return NewModel(dir, false, true)
}

// send delivers a message through Update and returns the new model.
func send(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	updated, _ := m.Update(msg)
	next, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", updated)
	}
	return next
}

// pump delivers messages and executes any cmds the updates return, feeding
// the resulting messages back through Update — the same loop Bubble Tea's
// runtime runs. Needed for the huh wizard, which advances fields via
// messages produced by its cmds (e.g. nextFieldMsg) rather than inline.
func pump(t *testing.T, m Model, msgs ...tea.Msg) Model {
	t.Helper()
	for _, msg := range msgs {
		var cmd tea.Cmd
		updated, cmd := m.Update(msg)
		next, ok := updated.(Model)
		if !ok {
			t.Fatalf("Update returned %T, want Model", updated)
		}
		m = next
		for cmd != nil {
			delivered := cmd()
			if delivered == nil {
				break
			}
			if batch, ok := delivered.(tea.BatchMsg); ok {
				for _, sub := range batch {
					if msg := sub(); msg != nil {
						m = pump(t, m, msg)
					}
				}
				break
			}
			updated, cmd = m.Update(delivered)
			next, ok := updated.(Model)
			if !ok {
				t.Fatalf("Update returned %T, want Model", updated)
			}
			m = next
		}
	}
	return m
}

func TestFilterCommands(t *testing.T) {
	if got := filterCommands("/st"); len(got) != 2 || got[0] != "/status" || got[1] != "/stats" {
		t.Errorf("filterCommands(/st) = %v, want [/status /stats]", got)
	}
	if got := filterCommands("/connect"); len(got) != 1 || got[0] != "/connect" {
		t.Errorf("filterCommands(/connect) = %v, want [/connect]", got)
	}
	if got := filterCommands("/zzz"); len(got) != 0 {
		t.Errorf("filterCommands(/zzz) = %v, want empty", got)
	}
}

func TestPaletteArrowAndEnter(t *testing.T) {
	m := testModel()
	m = send(t, m, runesMsg("/"))
	m = send(t, m, runesMsg("st"))
	if !m.paletteActive() {
		t.Fatal("palette should be active after typing /st")
	}
	if len(m.filtered) != 2 {
		t.Fatalf("filtered = %v, want [/status /stats]", m.filtered)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyDown}))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))

	if len(m.activity) == 0 || !strings.Contains(m.activity[len(m.activity)-1], "/stats") {
		t.Errorf("expected /stats executed, activity = %v", m.activity)
	}
	if m.queryText() != "" {
		t.Errorf("query should be cleared after execute, got %q", m.queryText())
	}
}

func TestPaletteWraparound(t *testing.T) {
	m := testModel()
	m = send(t, m, runesMsg("/"))
	m = send(t, m, runesMsg("s"))
	// Three matches: /status, /sessions, /stats. Up from the top wraps to last.
	if len(m.filtered) != 3 {
		t.Fatalf("filtered = %v, want 3 matches", m.filtered)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyUp}))
	if m.paletteIdx != 2 {
		t.Errorf("paletteIdx after up = %d, want 2 (wrapped)", m.paletteIdx)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	if !strings.Contains(m.activity[len(m.activity)-1], "/stats") {
		t.Errorf("expected /stats after wraparound, activity = %v", m.activity)
	}
}

func TestPaletteDigitFastSelect(t *testing.T) {
	m := testModel()
	m = send(t, m, runesMsg("/"))
	m = send(t, m, runesMsg("s"))
	// Digit 2 selects the 2nd filtered command (/sessions).
	m = send(t, m, runesMsg("2"))
	if !strings.Contains(m.activity[len(m.activity)-1], "/sessions") {
		t.Errorf("expected /sessions via digit fast-select, activity = %v", m.activity)
	}
}

func TestNumberedAlias(t *testing.T) {
	m := testModel()
	// Alias 4 maps to QUICK_COMMANDS[3] = /sessions (same indexing as Ink).
	m = send(t, m, runesMsg("4"))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	if !strings.Contains(m.activity[len(m.activity)-1], "/sessions") {
		t.Errorf("expected /sessions via alias 4, activity = %v", m.activity)
	}
}

func TestUnknownCommand(t *testing.T) {
	m := testModel()
	m = send(t, m, runesMsg("/nope"))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	if len(m.toasts) == 0 {
		t.Fatal("expected an error toast for an unknown command")
	}
	last := m.toasts[len(m.toasts)-1]
	if !strings.HasPrefix(last.message, IconFailure+" Unknown command: /nope") {
		t.Errorf("unknown-command toast = %q, want shared error format", last.message)
	}
}

func TestTabCycling(t *testing.T) {
	m := testModel()
	if m.tab != tabOverview {
		t.Fatal("default tab should be overview")
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyTab}))
	if m.tab != tabHistory {
		t.Errorf("tab after Tab = %v, want history", m.tab)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyTab}))
	if m.tab != tabHelp {
		t.Errorf("tab after Tab = %v, want help", m.tab)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyTab}))
	if m.tab != tabOverview {
		t.Errorf("tab after third Tab = %v, want wrap to overview", m.tab)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyShiftTab}))
	if m.tab != tabHelp {
		t.Errorf("tab after Shift+Tab = %v, want help", m.tab)
	}
}

func TestCtrlCDQuit(t *testing.T) {
	for _, key := range []tea.Key{tea.Key{Type: tea.KeyCtrlC}, tea.Key{Type: tea.KeyCtrlD}} {
		m := testModel()
		_, cmd := m.Update(keyPress(key))
		if cmd == nil {
			t.Fatal("expected tea.Quit command")
		}
		// tea.Quit is a tea.Cmd that returns tea.QuitMsg.
		if msg := cmd(); msg == nil {
			t.Fatal("expected a quit message")
		}
	}
}

func TestRevealAnimation(t *testing.T) {
	m := testModel()
	if m.revealStep != 0 {
		t.Fatalf("initial revealStep = %d, want 0", m.revealStep)
	}
	// Init must schedule the first reveal tick — a real run otherwise never
	// leaves revealStep 0 and the wordmark stays invisible. Init returns a
	// batch (prompt focus + reveal tick), so unwrap it.
	cmd := m.Init()
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("Init returned %T, want tea.BatchMsg", msg)
	}
	found := false
	for _, batched := range batch {
		if msg := batched(); msg != nil {
			if _, ok := msg.(revealTickMsg); ok {
				found = true
			}
		}
	}
	if !found {
		t.Error("Init batch does not contain revealTickMsg; the reveal would never start")
	}
	for i := 1; i <= RevealSteps; i++ {
		m = send(t, m, revealTickMsg{})
		if m.revealStep != i {
			t.Fatalf("revealStep after tick %d = %d, want %d", i, m.revealStep, i)
		}
	}
	// Animation is done; further ticks do nothing.
	m = send(t, m, revealTickMsg{})
	if m.revealStep != RevealSteps {
		t.Errorf("revealStep overshot = %d", m.revealStep)
	}
}

func TestToastExpiry(t *testing.T) {
	m := testModel()
	m = send(t, m, runesMsg("/status"))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	if len(m.toasts) != 1 {
		t.Fatalf("toasts = %d, want 1", len(m.toasts))
	}
	// Expire it by pushing the expiry past now.
	m.toasts[0].until = time.Now().Add(-time.Second)
	m = send(t, m, toastExpiredMsg{})
	if len(m.toasts) != 0 {
		t.Errorf("toasts after expiry = %d, want 0", len(m.toasts))
	}
}

func TestSetupWizardOpensOnFirstRun(t *testing.T) {
	m := testModelSetup()
	if m.state != stateSetup {
		t.Fatalf("startInSetup should open the wizard, state = %v", m.state)
	}
	// The runtime sends a window size at startup; huh needs it to lay out.
	m = pump(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	view := m.View()
	if !strings.Contains(view, "Welcome to OpenPeach") || !strings.Contains(view, "Connect") {
		t.Errorf("setup wizard should render the connect confirm:\n%s", view)
	}
}

func TestSetupWizardCompletesToDashboard(t *testing.T) {
	m := testModelSetup()
	m = pump(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	// Drive the form with Enter presses (confirm accept, multiselect accept,
	// final submit). pump() delivers the field-advance messages the form's
	// cmds produce, exactly like the runtime does.
	for i := 0; i < 10 && m.state == stateSetup; i++ {
		m = pump(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	}
	if m.state != stateDashboard {
		t.Fatalf("setup should complete to the dashboard, state = %v", m.state)
	}
	if m.setupForm != nil {
		t.Error("setup form should be released after completion")
	}
}

func TestSetupCommandReopensWizard(t *testing.T) {
	m := testModel()
	if m.state != stateDashboard {
		t.Fatal("default state should be the dashboard")
	}
	m = send(t, m, runesMsg("/setup"))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnter}))
	if m.state != stateSetup {
		t.Fatalf("/setup should open the wizard, state = %v", m.state)
	}
}

func TestNoColorView(t *testing.T) {
	// Construct with noColor=true: applyNoColor forces the global profile to
	// Ascii, and every component (ours and bubbles') is styled colorless, so
	// a missing ANSI is a real assertion even with color forced back on.
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	m := testModelNoColor()
	view := m.View()
	if strings.Contains(view, "\x1b[") {
		t.Errorf("no-color view must contain no ANSI escapes:\n%q", view)
	}
	if !strings.Contains(view, IconConnected) {
		t.Error("icons must still render under no-color")
	}
}

func TestColorView(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	m := testModel()
	// Complete the startup reveal so the banner glyphs are visible.
	for i := 0; i < RevealSteps; i++ {
		m = send(t, m, revealTickMsg{})
	}
	view := m.View()
	if !strings.Contains(view, "\x1b[") {
		t.Error("colored view should contain ANSI escapes")
	}
	if !strings.Contains(view, "Welcome to OpenPeach") {
		t.Error("banner header missing from overview")
	}
	if !strings.Contains(view, "Token-aware Claude Code hooks") {
		t.Error("wordmark tagline missing from overview")
	}
}

func TestHelpViewportScroll(t *testing.T) {
	m := testModel()
	m.noColor = true
	m.tab = tabHelp
	// Simulate a small terminal: the viewport shrinks below the content
	// height, which is what makes scrolling engage.
	m.height = 24
	m.helpViewport.Height = 10
	top := m.helpViewport.YOffset
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyDown}))
	if m.helpViewport.YOffset != top+1 {
		t.Errorf("help viewport did not scroll down on ↓: offset %d → %d", top, m.helpViewport.YOffset)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyUp}))
	if m.helpViewport.YOffset != top {
		t.Errorf("help viewport did not scroll up on ↑: offset %d, want %d", m.helpViewport.YOffset, top)
	}
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyEnd}))
	if !m.helpViewport.AtBottom() {
		t.Errorf("help viewport did not reach bottom on End: offset %d", m.helpViewport.YOffset)
	}
}

func TestRefreshSpinner(t *testing.T) {
	m := testModel()
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyCtrlR}))
	if !m.refreshing {
		t.Fatal("refreshing should be true after ctrl+r")
	}
	if !strings.Contains(m.View(), "Refreshing workspace") {
		t.Error("refresh spinner line missing from view")
	}
	// Completing the reload clears the spinner and refreshes the data.
	m = send(t, m, refreshDoneMsg{})
	if m.refreshing {
		t.Error("refreshing should be false after refresh completes")
	}
	// A second ctrl+r while refreshing is debounced.
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyCtrlR}))
	m = send(t, m, keyPress(tea.Key{Type: tea.KeyCtrlR}))
	if !m.refreshing {
		t.Error("second ctrl+r while refreshing should be debounced")
	}
}

func TestHelpTabRendersSections(t *testing.T) {
	m := testModel()
	m.noColor = true
	m.tab = tabHelp
	view := m.View()
	for _, want := range []string{"Setup", "Usage", "Account", "export", "doctor"} {
		if !strings.Contains(view, want) {
			t.Errorf("help tab missing %q", want)
		}
	}
}

func TestHistoryTabRenders(t *testing.T) {
	m := testModel()
	m.noColor = true
	m.tab = tabHistory
	view := m.View()
	if !strings.Contains(view, "History") {
		t.Error("history tab missing title")
	}
}
