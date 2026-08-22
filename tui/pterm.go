package main

import (
	"strings"

	"github.com/pterm/pterm"
)

// pterm helpers for the dashboard. Every helper builds a string via pterm's
// Sprint variants only — pterm's Print methods write straight to stdout and
// would corrupt Bubble Tea's screen, so the TUI never calls them.
//
// Color is handled through pterm's global switch: applyNoColor calls
// pterm.DisableColor(), after which every Sprint returns plain text (the
// same contract as the lipgloss palette and the CLI's NO_COLOR path).

// ptermGradient sweeps text from cream to deep peach using pterm's RGB.Fade,
// char by char — the pterm-native sibling of the lipgloss wordmark.
func ptermGradient(text string) string {
	if text == "" {
		return ""
	}
	cream := pterm.NewRGB(255, 240, 190) // #FFF0BE
	deep := pterm.NewRGB(255, 154, 134)  // #FF9A86
	runes := []rune(text)
	var b strings.Builder
	for i, r := range runes {
		color := cream.Fade(0, float32(max(len(runes)-1, 1)), float32(i), deep)
		b.WriteString(color.Sprint(string(r)))
	}
	return b.String()
}

// ptermSection renders a padded section header line.
func ptermSection(title string) string {
	return strings.TrimRight(pterm.DefaultSection.Sprint(title), "\n")
}

// ptermTable renders a bordered table with a styled header row. The default
// pterm header/separator styles are cyan and gray, which would break the
// peach identity — so every table element is re-styled onto the ramp
// (cream header, muted separators, 256-color indices matching the tones
// lipgloss emits).
func ptermTable(header []string, rows [][]string) string {
	data := pterm.TableData{header}
	for _, row := range rows {
		data = append(data, row)
	}
	cream := pterm.NewStyle(pterm.Color(229))    // #FFF0BE
	muted := pterm.NewStyle(pterm.Color(223))    // #FFD6A6
	deep := pterm.NewStyle(pterm.Color(210))     // #FF9A86
	out, err := pterm.DefaultTable.
		WithHasHeader(true).
		WithHeaderStyle(deep).
		WithSeparatorStyle(muted).
		WithRowSeparatorStyle(muted).
		WithHeaderRowSeparatorStyle(cream).
		WithData(data).
		Srender()
	if err != nil {
		return ""
	}
	return strings.TrimRight(out, "\n")
}
