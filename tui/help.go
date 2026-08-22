package main

import (
	"fmt"
	"strings"
)

type commandEntry struct {
	name        string
	description string
}

type helpSection struct {
	title    string
	commands []commandEntry
}

var helpSections = []helpSection{
	{
		title: "Setup",
		commands: []commandEntry{
			{"connect", "Connect OpenPeach hooks to the current project"},
			{"disconnect", "Remove OpenPeach hooks from the current project"},
			{"doctor", "Check the local OpenPeach and Claude Code environment"},
		},
	},
	{
		title: "Usage",
		commands: []commandEntry{
			{"export", "Generate a shareable savings report (md or json)"},
			{"status", "Show connection and today's savings in one line"},
			{"stats", "Show aggregate session statistics"},
			{"sessions", "List recent intervention sessions"},
			{"clean", "Delete old session logs"},
		},
	},
	{
		title: "Account",
		commands: []commandEntry{
			{"login", "Create local placeholder credentials"},
			{"logout", "Remove local placeholder credentials"},
			{"whoami", "Show local credential status"},
		},
	},
}

var helpOptions = []commandEntry{
	{"-h, --help", "Show this help"},
	{"-V, --version", "Show the version and Claude Code status"},
	{"--no-color", "Disable colored output"},
}

// getHelpLines mirrors getHelpLines() in src/commands/help.ts.
func getHelpLines() []string {
	var lines []string
	lines = append(lines, fmt.Sprintf("OpenPeach %s", Version))
	lines = append(lines, "Token-aware hooks for Claude Code. Run `openpeach` to launch the TUI.")
	for _, section := range helpSections {
		lines = append(lines, "", section.title)
		for _, entry := range section.commands {
			lines = append(lines, fmt.Sprintf("  %-14s%s", entry.name, entry.description))
		}
	}
	lines = append(lines, "", "Options")
	for _, entry := range helpOptions {
		lines = append(lines, fmt.Sprintf("  %-14s%s", entry.name, entry.description))
	}
	lines = append(lines, "", IconBullet+" Internal: hook posttooluse is invoked by Claude Code — no manual use needed.")
	return lines
}

// renderHelpView renders the Help tab through the scrollable bubbles
// viewport. Content is set once at construction (pre-colored for this
// model's noColor state); navigation keys scroll it in handleKey.
func (m Model) renderHelp() string {
	if m.helpViewport.Height <= 0 {
		return renderHelp(Palette{noColor: m.noColor})
	}
	return m.helpViewport.View()
}

// renderHelp builds the colored Help tab content.
func renderHelp(p Palette) string {
	lines := getHelpLines()
	var b strings.Builder
	for i, line := range lines {
		switch {
		case i == 0:
			b.WriteString(p.accent(line))
		case line == "":
			b.WriteString(line)
		case !strings.HasPrefix(line, "  "):
			b.WriteString(p.primary(line))
		default:
			b.WriteString(p.muted(line))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
