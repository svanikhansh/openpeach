package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	// The setup wizard owns the full screen while active.
	if m.state == stateSetup && m.setupForm != nil {
		return m.setupForm.View()
	}

	m.recomputeFiltered()
	p := Palette{noColor: m.noColor}
	width := m.width
	if width < 80 {
		width = 80
	}

	var b strings.Builder

	// Tabs.
	b.WriteString(m.renderTabBar(p))
	b.WriteString("\n\n")

	// Tab content.
	switch m.tab {
	case tabOverview:
		b.WriteString(m.renderOverview(p, width))
	case tabHistory:
		b.WriteString(m.renderHistory(p, width))
	case tabHelp:
		b.WriteString(m.renderHelp())
	}
	b.WriteString("\n")

	// Refresh spinner: visible while a Ctrl+R reload is in flight.
	if m.refreshing {
		b.WriteString(m.refreshSpinner.View() + " Refreshing workspace...")
		b.WriteString("\n")
	}

	// Activity feed.
	if len(m.activity) > 0 {
		b.WriteString("\n")
		for i, line := range m.activity {
			if i == len(m.activity)-1 {
				b.WriteString(p.accent(line))
			} else {
				b.WriteString(p.muted(line))
			}
			b.WriteString("\n")
		}
	}

	// Workspace context.
	b.WriteString("\n")
	b.WriteString(m.renderWorkspaceContext(p))

	// Toasts.
	if len(m.toasts) > 0 {
		b.WriteString("\n")
		for _, t := range m.toasts {
			b.WriteString(t.color(p))
			b.WriteString("\n")
		}
	}

	// Prompt + palette.
	b.WriteString("\n")
	b.WriteString(m.renderPrompt(p, width))

	// Keybinding bar (bubbles help view).
	b.WriteString("\n")
	b.WriteString(m.helpModel.View(appKeyMap{}))

	return strings.TrimRight(b.String(), "\n")
}

// ── Tab bar ─────────────────────────────────────────────────────────────────
func (m Model) renderTabBar(p Palette) string {
	var pills []string
	for i, label := range tabLabels {
		style := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			MarginRight(1)
		active := tabID(i) == m.tab
		text := p.muted(label)
		if active {
			text = p.accent(label)
			if !p.noColor {
				style = style.BorderForeground(lipgloss.Color(ColorPrimary))
			}
		} else if !p.noColor {
			style = style.BorderForeground(lipgloss.Color(ColorMuted))
		}
		pills = append(pills, style.Render(text))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, pills...)
}

// ── Overview tab ────────────────────────────────────────────────────────────
func (m Model) renderOverview(p Palette, width int) string {
	var b strings.Builder

	// Header frame: wordmark (gradient, bold) + tagline, revealed left-to-right.
	title := "┌  Welcome to OpenPeach"
	b.WriteString(p.accent(title))
	b.WriteString(strings.Repeat(" ", width-lipgloss.Width(title)-1))
	b.WriteString(p.accent("┐"))
	b.WriteString("\n")
	b.WriteString("  " + renderBanner(p, m.revealStep))
	b.WriteString("\n")
	footer := "└"
	b.WriteString(p.accent(footer))
	b.WriteString(strings.Repeat(" ", width-lipgloss.Width(footer)-len("CLI Version "+Version)-2))
	b.WriteString(p.muted("CLI Version " + Version + "  "))
	b.WriteString("\n")

	// Status lines.
	b.WriteString(p.muted("Version " + Version + " " + IconBullet + " Commit dev-build"))
	b.WriteString("\n\n")

	dot := p.muted(IconConnected)
	hookText := "Hook: Not connected"
	if m.hook.IsConnected {
		dot = p.success(IconConnected)
		hookText = "Hook: Connected"
	}
	b.WriteString(dot + " " + p.accent(hookText))
	b.WriteString("\n")
	b.WriteString(p.primary(IconConnected) + " " + p.accent("Active Interceptors: PostToolUse (Bash, Read, Grep)"))
	b.WriteString("\n")
	b.WriteString(p.secondary(IconConnected) + " " + p.accent("Session: "+m.sessionLabel()))
	b.WriteString("\n\n")

	// Dashboard hero: the tokens-saved number sweeps the peach ramp through
	// pterm's RGB.Fade, with the engine state beside it.
	engine := "Inactive"
	if m.hook.IsConnected {
		engine = "Active"
	}
	b.WriteString(p.muted("Savings Engine " + IconBullet + " "))
	b.WriteString(p.success(engine))
	b.WriteString(" " + IconBullet + " ")
	b.WriteString(ptermGradient(fmt.Sprintf("%d", m.report.AllTime.TokensSaved)))
	b.WriteString(p.muted(" tokens saved"))
	b.WriteString(" " + IconBullet + " ")
	b.WriteString(p.accent(fmt.Sprintf("%d interventions", m.report.AllTime.Interventions)))
	b.WriteString("\n")

	if m.report.AllTime.Interventions == 0 {
		b.WriteString(p.muted("No savings yet. Run /setup to connect hooks."))
	} else {
		// pterm table: all-time vs last-7-days at a glance.
		b.WriteString(ptermTable(
			[]string{"Metric", "All-time", "Last 7 days"},
			[][]string{
				{"Interventions", fmt.Sprintf("%d", m.report.AllTime.Interventions), fmt.Sprintf("%d", m.report.Last7.Interventions)},
				{"Tokens saved", fmt.Sprintf("%d", m.report.AllTime.TokensSaved), fmt.Sprintf("%d", m.report.Last7.TokensSaved)},
			},
		))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Savings trend panel with bubbles progress bars.
	b.WriteString(m.renderSavingsTrend(p, width))

	return strings.TrimRight(b.String(), "\n")
}

func (m Model) sessionLabel() string {
	if m.hook.CurrentSessionID == "" {
		return "none"
	}
	id := m.hook.CurrentSessionID
	if len(id) > 8 {
		return id[:8] + "..."
	}
	return id
}

func (m Model) renderSavingsTrend(p Palette, width int) string {
	var content strings.Builder
	content.WriteString(p.primary("Savings trend"))
	content.WriteString("\n")
	if m.report.AllTime.Interventions == 0 {
		content.WriteString(p.muted("No savings yet. Run `peach connect` to start recording."))
	} else {
		current := m.report.Last7.TokensSaved
		prior := m.report.Prior7.TokensSaved
		maximum := current
		if prior > maximum {
			maximum = prior
		}
		percent := func(value int) float64 {
			if maximum == 0 {
				return 0
			}
			return float64(value) / float64(maximum)
		}
		// Render at the target percentage directly (no spring animation needed
		// for static data).
		currentBar := m.trendCurrent.ViewAs(percent(current))
		priorBar := m.trendPrior.ViewAs(percent(prior))

		delta := current - prior
		sign := "+"
		if delta < 0 {
			sign = ""
		}
		content.WriteString(p.muted("This 7d  "))
		content.WriteString(currentBar)
		content.WriteString(" " + p.accent(fmt.Sprintf("%d tokens", current)))
		content.WriteString("\n")
		content.WriteString(p.muted("Prior 7d "))
		content.WriteString(priorBar)
		content.WriteString(" " + p.secondary(fmt.Sprintf("%d tokens (%s%d)", prior, sign, delta)))
	}
	return p.panelStyle(false).Width(max(width-4, 10)).Render(content.String())
}

// ── History tab ─────────────────────────────────────────────────────────────
func (m Model) renderHistory(p Palette, width int) string {
	sessions := m.report.Sessions
	if len(sessions) > 5 {
		sessions = sessions[:5]
	}

	var content strings.Builder
	content.WriteString(p.primary("History"))
	content.WriteString("\n")

	if len(sessions) == 0 {
		content.WriteString(p.muted("No sessions recorded yet. Run `peach connect` to get started."))
	} else {
		rows := make([]table.Row, 0, len(sessions))
		for _, session := range sessions {
			rows = append(rows, table.Row{
				formatSessionID(session.SessionID, 12),
				session.Date,
				fmt.Sprintf("%d", session.Interventions),
				fmt.Sprintf("%d", session.TokensSaved),
			})
		}
		m.historyTable.SetRows(rows)
		m.historyTable.SetWidth(max(width-4-4, 30))
		m.historyTable.SetHeight(len(rows) + 1)
		content.WriteString(m.historyTable.View())
	}
	return p.panelStyle(false).Width(max(width-4, 10)).Render(content.String())
}

// ── Workspace context ───────────────────────────────────────────────────────
func (m Model) renderWorkspaceContext(p Palette) string {
	var b strings.Builder
	marker := dirtyMarker(m.git.Dirty)
	b.WriteString(p.muted(m.git.Cwd + " [git: "))
	b.WriteString(p.primary(m.git.Branch + marker))
	b.WriteString(p.muted("]"))
	b.WriteString("\n")

	if m.hook.IsConnected {
		b.WriteString(p.success(IconConnected + " Hook: Connected"))
	} else {
		b.WriteString(p.muted(IconDisconnected + " Hook: Not connected (run peach connect)"))
	}
	b.WriteString("\n")

	if m.hook.CurrentSessionID != "" {
		b.WriteString(p.muted(fmt.Sprintf("Session: %s %s Interventions: %d %s Tokens saved: ~%d",
			m.sessionLabel(), IconBullet, m.report.AllTime.Interventions, IconBullet, m.report.AllTime.TokensSaved)))
	}
	return strings.TrimRight(b.String(), "\n")
}

func dirtyMarker(dirty bool) string {
	if dirty {
		return " *"
	}
	return ""
}

// ── Prompt + palette ────────────────────────────────────────────────────────
func (m Model) renderPrompt(p Palette, width int) string {
	var content strings.Builder

	if m.paletteActive() && len(m.filtered) > 0 {
		for i, command := range m.filtered {
			if i == m.paletteIdx {
				content.WriteString(p.primary(IconArrow) + " " + p.accent(command))
			} else {
				content.WriteString("  " + p.muted(command))
			}
			content.WriteString("\n")
		}
	}

	// bubbles textinput renders the prompt marker, the value (or its
	// placeholder when empty), and a blinking block cursor.
	content.WriteString(m.prompt.View())

	return p.panelStyle(true).Width(max(width-4, 10)).Render(content.String())
}
