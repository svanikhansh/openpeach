package main

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// RenderSnapshot logs the full TUI at reveal completion, all three tabs, the
// open palette, and the NO_COLOR variant. Run with `go test -v -run Render`.
func TestRenderSnapshots(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	m := testModel()
	m.width = 120

	t.Log("\n=== STARTUP FRAME 1 (reveal start) ===\n" + strip(m.View()))
	m.revealStep = 5
	t.Log("\n=== STARTUP FRAME MID (reveal 50%) ===\n" + strip(m.View()))
	m.revealStep = RevealSteps
	t.Log("\n=== TAB: OVERVIEW ===\n" + strip(m.View()))

	m.tab = tabHistory
	t.Log("\n=== TAB: HISTORY ===\n" + strip(m.View()))

	m.tab = tabHelp
	t.Log("\n=== TAB: HELP ===\n" + strip(m.View()))

	// Palette filtered to "/st".
	m.tab = tabOverview
	m.prompt.SetValue("/st")
	m.recomputeFiltered()
	t.Log("\n=== PALETTE FILTER \"/st\" ===\n" + strip(m.View()))

	// Setup wizard: the huh form shown on first launch in an unconnected
	// project, laid out with a real window size (huh needs one to render).
	ms := testModelSetup()
	ms.Update(tea.WindowSizeMsg{Width: 110, Height: 28})
	t.Log("\n=== SETUP WIZARD ===\n" + strip(ms.View()))

	// NO_COLOR: raw output with zero ANSI while icons still render.
	mn := testModelNoColor()
	mn.width = 120
	mn.revealStep = RevealSteps
	raw := mn.View()
	if strings.Contains(raw, "\x1b[") {
		t.Error("no-color snapshot must contain no ANSI")
	}
	t.Log("\n=== NO_COLOR OVERVIEW (raw) ===\n" + raw)

	// Persist the color snapshots for the design review.
	var out strings.Builder
	out.WriteString("=== STARTUP FRAME 1 (reveal start) ===\n")
	m2 := testModel()
	m2.width = 120
	out.WriteString(strip(m2.View()) + "\n\n")
	m2.revealStep = 5
	out.WriteString("=== STARTUP FRAME MID (reveal 50%) ===\n" + strip(m2.View()) + "\n\n")
	m2.revealStep = RevealSteps
	out.WriteString("=== TAB: OVERVIEW ===\n" + strip(m2.View()) + "\n\n")
	m2.tab = tabHistory
	out.WriteString("=== TAB: HISTORY ===\n" + strip(m2.View()) + "\n\n")
	m2.tab = tabHelp
	out.WriteString("=== TAB: HELP ===\n" + strip(m2.View()) + "\n\n")
	m2.tab = tabOverview
	m2.prompt.SetValue("/st")
	m2.recomputeFiltered()
	out.WriteString("=== PALETTE FILTER \"/st\" ===\n" + strip(m2.View()))
	os.WriteFile("/tmp/tui-snapshots.txt", []byte(out.String()), 0o644)
}

func strip(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\x1b' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
