package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
	"github.com/svanikhansh/OpenPeach/go/internal/sessionstats"
)

func populatedModel() *uiModel {
	m := &uiModel{
		filterInput:  textinput.New(),
		commandItems: quickCommands,
	}
	m.width = 80
	m.height = 24
	m.revealDone = true
	m.connected = true
	m.gitBranch = "main"
	m.currentSessionID = "test-abc123"
	m.session = sessionstats.SessionStatsReport{
		AllTime:   sessionstats.StatsPeriod{Sessions: 1, Interventions: 1, TokensSaved: 375, AverageTokensSavedPerIntervention: 375},
		Today:     sessionstats.StatsPeriod{Sessions: 1, Interventions: 1, TokensSaved: 375, AverageTokensSavedPerIntervention: 375},
		Last7Days: sessionstats.StatsPeriod{Sessions: 1, Interventions: 1, TokensSaved: 375, AverageTokensSavedPerIntervention: 375},
		Prior7Days: sessionstats.StatsPeriod{},
		Sessions: []sessionstats.SessionSummary{
			{SessionID: "test-abc123", DisplaySessionID: "test-abc...", Date: "2026-08-22", Interventions: 1, TokensSaved: 375},
		},
	}
	m.sessionLoaded = true
	return m
}

func TestOverviewTabContent(t *testing.T) {
	brand.ColorEnabled = true
	m := populatedModel()
	view := m.View()
	verify(t, view, "OpenPeach", "wordmark")
	verify(t, view, "Token-aware Claude Code hooks", "tagline")
	verify(t, view, "Hook: Connected", "connection status")
	verify(t, view, "PostToolUse", "interceptors")
	verify(t, view, "Savings trend", "savings panel")
}

func TestHistoryTabContent(t *testing.T) {
	brand.ColorEnabled = true
	m := populatedModel()
	m.tab = tabHistory
	view := m.View()
	verify(t, view, "History", "tab title")
	verify(t, view, "test-abc...", "session ID")
	verify(t, view, "2026-08-22", "session date")
}

func TestHelpTabContent(t *testing.T) {
	brand.ColorEnabled = true
	m := populatedModel()
	m.tab = tabHelp
	view := m.View()
	verify(t, view, "Setup", "section header")
	verify(t, view, "connect", "connect command")
	verify(t, view, "Token-aware hooks", "tagline")
}

func TestTabCycling(t *testing.T) {
	m := populatedModel()
	if m.tab != tabOverview {
		t.Fatal("default tab must be overview")
	}
	m.cycleTab(1)
	if m.tab != tabHistory {
		t.Error("Tab should advance to history")
	}
	m.cycleTab(-1)
	if m.tab != tabOverview {
		t.Error("Tab should go back to overview")
	}
	m.cycleTab(-1)
	if m.tab != tabHelp {
		t.Error("Tab should wrap from overview to help")
	}
	m.cycleTab(1)
	if m.tab != tabOverview {
		t.Error("Tab should wrap from help to overview")
	}
}

func TestNO_COLOR_ByteClean(t *testing.T) {
	brand.ColorEnabled = false
	m := populatedModel()
	view := m.View()

	// Byte-level proof: no escape byte (0x1b) anywhere in the output
	if bytes.Contains([]byte(view), []byte{0x1b}) {
		idx := bytes.IndexByte([]byte(view), 0x1b)
		t.Errorf("NO_COLOR mode emitted ESC byte at offset %d near: %q", idx, view[max(0,idx-10):min(len(view), idx+20)])
	}

	// Content integrity: readable text survives
	verify(t, view, "OpenPeach", "wordmark in --no-color")
	verify(t, view, "Hook: Connected", "hook in --no-color")
	verify(t, view, "Tokens intercepted", "savings text in --no-color")

	// Hex dump the first bytes for the record
	t.Logf("NO_COLOR byte check: %d bytes, first 20 hex: %x", len(view), view[:min(20, len(view))])
	t.Logf("NO_COLOR ESC check: no 0x1b bytes found (would have failed above)")
}

func TestCtrlAndDExit(t *testing.T) {
	// Ctrl+C
	_, cmd := (&uiModel{}).Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("Ctrl+C must return a command")
	}
	// Ctrl+D
	_, cmd = (&uiModel{}).Update(tea.KeyMsg{Type: tea.KeyCtrlD})
	if cmd == nil {
		t.Error("Ctrl+D must return a command")
	}
}

func TestPaletteOpensWithSlash(t *testing.T) {
	brand.ColorEnabled = true
	m := populatedModel()

	// Send slash key
	m = m.dispatch(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !m.paletteOpen {
		t.Fatal("Slash must open the command palette")
	}
	view := m.View()
	verify(t, view, "Command Palette", "palette header")
	verify(t, view, "/connect", "connect in palette")
}

func TestPaletteClosesWithEsc(t *testing.T) {
	m := populatedModel()
	m.paletteOpen = true
	m.filterInput.SetValue("/st")
	m.filterInput.Focus()
	m = m.dispatch(tea.KeyMsg{Type: tea.KeyEsc})
	if m.paletteOpen {
		t.Error("Esc must close the palette")
	}
}

func TestPaletteFiltering(t *testing.T) {
	brand.ColorEnabled = true
	m := populatedModel()
	m.paletteOpen = true
	m.filterInput.SetValue("/st")
	m.filterInput.Focus()
	view := m.View()
	// Filtering: should show /status and /stats but not /connect (since input is /st)
	if !strings.Contains(view, "/status") {
		t.Error("Filter '/st' should match /status")
	}
	if strings.Contains(view, "/connect") && m.filterInput.Value() == "/st" {
		t.Error("Filter '/st' should not match /connect")
	}
}

func TestTabSwitchingWithShiftTab(t *testing.T) {
	m := populatedModel()
	m = m.dispatch(tea.KeyMsg{Type: tea.KeyTab, Alt: true})
	if m.tab != tabHelp {
		t.Errorf("Alt+Tab should cycle back from overview to help, got tab=%d", m.tab)
	}
	m = m.dispatch(tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != tabOverview {
		t.Errorf("Tab should cycle forward from help to overview, got tab=%d", m.tab)
	}
}

// ── helpers ──

func (m *uiModel) dispatch(msg tea.Msg) *uiModel {
	newModel, _ := m.Update(msg)
	return newModel.(*uiModel)
}

func verify(t *testing.T, view, fixture, label string) {
	t.Helper()
	if !strings.Contains(view, fixture) {
		t.Errorf("%s: view should contain %q", label, fixture)
	}
}