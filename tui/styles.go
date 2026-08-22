package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/pterm/pterm"
)

// ── Palette ─────────────────────────────────────────────────────────────────
// The four-tone peach ramp — the OpenPeach identity.
const (
	PeachDeep  = "#FF9A86" // emphasis, focus, errors
	PeachMid   = "#FFB399" // secondary states
	PeachLight = "#FFD6A6" // subdued text
	PeachCream = "#FFF0BE" // brightest highlight, surfaces
)

// Semantic role mapping onto the ramp (mirrors src/brand.ts).
const (
	ColorPrimary   = PeachDeep
	ColorSecondary = PeachMid
	ColorSuccess   = PeachMid
	ColorWarning   = PeachLight
	ColorError     = PeachDeep
	ColorMuted     = PeachLight
	ColorAccent    = PeachCream
	ColorSurface   = PeachCream
)

// Canonical icons — the only symbols used for status, state, and list markers.
const (
	IconSuccess      = "✓"
	IconFailure      = "✗"
	IconWarning      = "⚠"
	IconConnected    = "●"
	IconDisconnected = "○"
	IconArrow        = "→"
	IconBullet       = "・"
	Version          = "0.2.0"
)

// applyNoColor forces the global Lip Gloss color profile to Ascii and disables
// pterm colors, so every renderer — including bubbles components with their
// own internal styles and the pterm dashboard helpers — emits zero color.
// Plain-text helpers below remain as a second line of defense.
func applyNoColor(noColor bool) {
	if noColor {
		lipgloss.SetColorProfile(termenv.Ascii)
		pterm.DisableColor()
	}
}

// newTrendBar builds a savings-trend progress bar. Solid peach fill avoids
// the gradient interpolation artifacts in 256-color terminals; under noColor
// the bar's own termenv profile is pinned to Ascii so it emits zero ANSI
// (progress renders through its own profile, not Lip Gloss's).
func newTrendBar(noColor bool) progress.Model {
	opts := []progress.Option{
		progress.WithSolidFill(PeachMid),
		progress.WithWidth(12),
		progress.WithoutPercentage(),
	}
	if noColor {
		opts = append(opts, progress.WithColorProfile(termenv.Ascii))
	}
	bar := progress.New(opts...)
	bar.EmptyColor = PeachLight
	return bar
}

// Palette renders text with the peach ramp; when noColor is set it returns
// plain text (icons still render, zero ANSI). Borders always render their
// box characters, matching the Ink TUI's NO_COLOR behavior.
type Palette struct {
	noColor bool
}

func (p Palette) paint(hex, text string) string {
	if p.noColor || text == "" {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render(text)
}

func (p Palette) primary(text string) string   { return p.paint(ColorPrimary, text) }
func (p Palette) secondary(text string) string { return p.paint(ColorSecondary, text) }
func (p Palette) muted(text string) string     { return p.paint(ColorMuted, text) }
func (p Palette) accent(text string) string    { return p.paint(ColorAccent, text) }
func (p Palette) success(text string) string   { return p.paint(ColorSuccess, text) }
func (p Palette) warning(text string) string   { return p.paint(ColorWarning, text) }
func (p Palette) error(text string) string     { return p.paint(ColorError, text) }

// textStyle builds a Lip Gloss style for bubbles components; colors are
// dropped under noColor so component output stays plain too.
func (p Palette) textStyle(color string) lipgloss.Style {
	style := lipgloss.NewStyle()
	if !p.noColor {
		style = style.Foreground(lipgloss.Color(color))
	}
	return style
}

// boldTextStyle is textStyle plus bold emphasis.
func (p Palette) boldTextStyle(color string) lipgloss.Style {
	return p.textStyle(color).Bold(true)
}

// panelStyle builds a rounded-border panel; the border color is dropped under
// noColor but the box characters remain.
func (p Palette) panelStyle(focused bool) lipgloss.Style {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)
	if !p.noColor {
		color := ColorMuted
		if focused {
			color = ColorPrimary
		}
		style = style.BorderForeground(lipgloss.Color(color))
	}
	return style
}

// wordmark renders the brand line bold through the four-tone ramp, char by
// char — the TUI's signature gradient (cream sweeping to deep peach).
func (p Palette) wordmark(text string) string {
	if p.noColor || text == "" {
		return text
	}
	ramp := []string{ColorAccent, ColorSurface, ColorSecondary, ColorPrimary}
	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		idx := i * len(ramp) / max(len(runes), 1)
		if idx >= len(ramp) {
			idx = len(ramp) - 1
		}
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ramp[idx])).Render(string(r)))
	}
	return b.String()
}

// gradient sweeps text through the four-tone ramp, char by char (no bold).
func (p Palette) gradient(text string) string {
	if p.noColor || text == "" {
		return text
	}
	ramp := []string{ColorAccent, ColorSurface, ColorSecondary, ColorPrimary}
	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		idx := i * len(ramp) / max(len(runes), 1)
		if idx >= len(ramp) {
			idx = len(ramp) - 1
		}
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ramp[idx])).Render(string(r)))
	}
	return b.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// formatError mirrors src/brand.ts: what failed, then a one-line fix hint.
func formatError(subject, fix string) string {
	line := IconFailure + " " + subject
	if fix != "" {
		return line + "\n  Fix: " + fix
	}
	return line
}
