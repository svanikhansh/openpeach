// Package brand provides the OpenPeach design system: the sunset gradient
// palette, canonical icons, shared error formatting, and Lip Gloss style
// constructors. Every CLI command renders through these helpers so output
// is visually consistent whether Lip Gloss, NO_COLOR, or --no-color.
package brand

import (
	"github.com/charmbracelet/lipgloss"
)

// ── Palette ────────────────────────────────────────────────────────────────

// The four-tone peach ramp — the OpenPeach identity. Semantic keys map onto
// the ramp by depth: deepest for emphasis/focus, mid for secondary states,
// light for subdued text, cream for highlights.
const (
	Primary   = "#FF9A86"
	Secondary = "#FFB399"
	Success   = "#FFB399"
	Warning   = "#FFD6A6"
	Error     = "#FF9A86"
	Muted     = "#FFD6A6"
	Accent    = "#FFF0BE"
	Surface   = "#FFF0BE"
)

// ── Canonical icons ────────────────────────────────────────────────────────

const (
	IconSuccess = "✓"
	IconFailure = "✗"
	IconWarning = "⚠"
	IconConnected    = "●"
	IconDisconnected = "○"
	IconArrow        = "→"
	IconBullet       = "・"
)

var Indent = "  "

// ── Lip Gloss styles ───────────────────────────────────────────────────────

// ColorEnabled controls whether styles produce color output. Set to false
// for --no-color or piped output.
var ColorEnabled = true

func style(color string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

func SuccessText(text string) string {
	if !ColorEnabled {
		return IconSuccess + " " + text
	}
	return style(Success).Render(IconSuccess + " " + text)
}

func FailureText(text string) string {
	if !ColorEnabled {
		return IconFailure + " " + text
	}
	return style(Error).Render(IconFailure + " " + text)
}

func WarningText(text string) string {
	if !ColorEnabled {
		return IconWarning + " " + text
	}
	return style(Warning).Render(IconWarning + " " + text)
}

func ConnectedText(text string) string {
	if !ColorEnabled {
		return IconConnected + " " + text
	}
	return style(Success).Render(IconConnected + " " + text)
}

func DisconnectedText(text string) string {
	if !ColorEnabled {
		return IconDisconnected + " " + text
	}
	return style(Muted).Render(IconDisconnected + " " + text)
}

func ArrowText(text string) string {
	if !ColorEnabled {
		return IconArrow + " " + text
	}
	return style(Primary).Render(IconArrow + " " + text)
}

func BulletText(text string) string {
	if !ColorEnabled {
		return IconBullet + " " + text
	}
	return style(Muted).Render(IconBullet + " " + text)
}

func MutedText(text string) string {
	if !ColorEnabled {
		return text
	}
	return style(Muted).Render(text)
}

func AccentText(text string) string {
	if !ColorEnabled {
		return text
	}
	return style(Accent).Render(text)
}

func PrimaryText(text string) string {
	if !ColorEnabled {
		return text
	}
	return style(Primary).Render(text)
}

func SecondaryText(text string) string {
	if !ColorEnabled {
		return text
	}
	return style(Secondary).Render(text)
}

func IndentText(text string) string {
	if !ColorEnabled {
		return Indent + text
	}
	return style(Muted).Render(Indent + text)
}

// BoldStyle returns a bold variant with the given color.
func BoldStyle(color string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
}

func BoldText(text, color string) string {
	if !ColorEnabled {
		return text
	}
	return BoldStyle(color).Render(text)
}

func BoldSuccess(text string) string {
	if !ColorEnabled {
		return IconSuccess + " " + text
	}
	return BoldStyle(Success).Render(IconSuccess + " " + text)
}

func BoldWarning(text string) string {
	if !ColorEnabled {
		return IconWarning + " " + text
	}
	return BoldStyle(Warning).Render(IconWarning + " " + text)
}

// ── Shared error formatting ───────────────────────────────────────────────

// FormatError returns the standard error line: ✗ subject, followed by a
// fix hint on the next line if provided.
func FormatError(subject, fix string) string {
	if !ColorEnabled {
		line := IconFailure + " " + subject
		if fix != "" {
			line += "\n" + Indent + "Fix: " + fix
		}
		return line
	}
	line := style(Error).Render(IconFailure) + " " + subject
	if fix != "" {
		line += "\n" + MutedText(Indent+"Fix: "+fix)
	}
	return line
}

// ── Gradient helpers ───────────────────────────────────────────────────────

// SunsetGradient returns a Lip Gloss style that uses a foreground color from
// the peach ramp. For a true gradient across a wordmark you'd use multiple
// characters; this provides the accent color for single-line branding.
func SunsetGradient(text string) string {
	if !ColorEnabled {
		return text
	}
	return style(Accent).Bold(true).Render(text)
}

// ── Design system ──────────────────────────────────────────────────────────

// StyleKeyValue formats a label with a styled key and muted value.
func StyleKeyValue(key, value string) string {
	k := AccentText(key)
	v := MutedText(" " + value)
	return k + v
}