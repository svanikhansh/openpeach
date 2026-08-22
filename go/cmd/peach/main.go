// peach is the OpenPeach CLI — a fast, token-optimizing hook manager for
// Claude Code. The CLI mirrors every command and option from the TypeScript
// original. Run `peach` bare to launch the TUI (future: Go TUI; for now just
// shows help). `peach hook posttooluse` is invoked by Claude Code internally.
package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
)

var (
	// Global flags
	flagNoColor bool
	flagJSON    bool

	rootCmd = &cobra.Command{
		Use:   "peach [command]",
		Short: "OpenPeach CLI — token optimization for Claude Code",
		Long:  brand.AccentText("OpenPeach") + " " + brand.MutedText("— token-aware hooks for Claude Code."),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Bare `peach` with no args launches the interactive TUI.
			// If stdin isn't a TTY, fall back to help.
			return launchTUI()
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	versionCmd = &cobra.Command{
		Use:   "version",
		Short: "Show the version and Claude Code status",
		RunE: func(cmd *cobra.Command, args []string) error {
			printVersion()
			return nil
		},
	}
)

const VERSION = "0.2.0"
const requiredClaudeMajor = 2
const requiredClaudeMinor = 1
const requiredClaudePatch = 121

func init() {
	cobra.EnableCommandSorting = false
	rootCmd.CompletionOptions.DisableDefaultCmd = true

	// Persistent flags (available on all subcommands)
	rootCmd.PersistentFlags().BoolVar(&flagNoColor, "no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Print machine-readable JSON")

	// Process --no-color before any command runs
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if flagNoColor || os.Getenv("NO_COLOR") != "" {
			brand.ColorEnabled = false
		}
		return nil
	}

	// Register subcommands (order matches TS cli.ts)
	rootCmd.AddCommand(connectCmd)
	rootCmd.AddCommand(disconnectCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(sessionsCmd)
	rootCmd.AddCommand(cleanCmd)
	// hook posttooluse is handled separately (cmd/hook/main.go)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(whoamiCmd)
	rootCmd.AddCommand(statsCmd)
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, brand.FormatError(err.Error(), ""))
		os.Exit(1)
	}
}

// ── Version with Claude Code check ────────────────────────────────────────

func resolveCommand(name string) (string, bool) {
	p, err := exec.LookPath(name)
	return p, err == nil
}

func runVersionCommand(name string) (string, bool) {
	out, err := exec.Command(name, "--version").CombinedOutput()
	return string(out), err == nil
}

func parseVersion(out string) [3]int {
	// Match patterns like "v2.1.121" or "2.1.121"
	var major, minor, patch int
	n, _ := fmt.Sscanf(out, "%d.%d.%d", &major, &minor, &patch)
	if n == 3 {
		return [3]int{major, minor, patch}
	}
	// Try with v prefix
	n, _ = fmt.Sscanf(out, "v%d.%d.%d", &major, &minor, &patch)
	if n == 3 {
		return [3]int{major, minor, patch}
	}
	return [3]int{0, 0, 0}
}

func isVersionAtLeast(actual [3]int, required [3]int) bool {
	for i := 0; i < 3; i++ {
		if actual[i] != required[i] {
			return actual[i] > required[i]
		}
	}
	return true
}

func printVersion() {
	claudePath, found := resolveCommand("claude")
	var versionText, statusText string
	meetsMinimum := false

	if found {
		out, ok := runVersionCommand("claude")
		if !ok {
			out = ""
		}
		parsed := parseVersion(out)
		if parsed[0] > 0 {
			versionText = fmt.Sprintf("%d.%d.%d", parsed[0], parsed[1], parsed[2])
			meetsMinimum = isVersionAtLeast(parsed, [3]int{requiredClaudeMajor, requiredClaudeMinor, requiredClaudePatch})
		} else {
			versionText = "unknown"
		}
	} else {
		versionText = "not found"
		claudePath = "not found"
	}

	if meetsMinimum {
		statusText = brand.SuccessText("met")
	} else {
		statusText = brand.WarningText("NOT met")
	}

	fmt.Printf("OpenPeach %s %s Claude Code %s %s minimum %s (needs >= %d.%d.%d)\n",
		VERSION,
		brand.IconBullet,
		versionText,
		brand.IconBullet,
		statusText,
		requiredClaudeMajor, requiredClaudeMinor, requiredClaudePatch,
	)
	_ = claudePath // used for lookup, not displayed
}

// ── TUI launch ─────────────────────────────────────────────────────────────

func launchTUI() error {
	fi, err := os.Stdin.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		fmt.Println(brand.MutedText("OpenPeach TUI requires an interactive terminal."))
		fmt.Println(brand.MutedText("Run `peach --help` to see available CLI commands."))
		return nil
	}

	m := newUIModel(flagNoColor)
	p := tea.NewProgram(&m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI failed: %w", err)
	}
	return nil
}