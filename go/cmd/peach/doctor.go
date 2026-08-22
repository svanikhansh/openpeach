package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
)

type checkResult struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

func collectChecks(cwd string) []checkResult {
	var checks []checkResult

	// 1. Node.js >= 18 — but since this is a Go binary, check Go version or just note
	// We keep this check for parity with the TS version but adapt: check if peach
	// can resolve itself (since we're the binary we're already running)
	peachPath, peachFound := resolveCommand("peach")

	// 2. Claude Code resolves and --version succeeds
	claudePath, claudeFound := resolveCommand("claude")
	claudeVersionOutput := ""
	if claudeFound {
		out, ok := runVersionCommand("claude")
		if ok {
			claudeVersionOutput = stringsTrim(out)
		}
	}
	claudeResolved := claudeFound && claudeVersionOutput != ""

	// 3. Claude Code >= 2.1.121
	parsed := parseVersion(claudeVersionOutput)
	claudeVersionMet := false
	if parsed[0] > 0 {
		claudeVersionMet = isVersionAtLeast(parsed, [3]int{requiredClaudeMajor, requiredClaudeMinor, requiredClaudePatch})
	}

	checks = append(checks, checkResult{
		Name:   "peach resolves on PATH",
		Passed: peachFound,
		Detail: func() string {
			if peachFound {
				return peachPath
			}
			return "peach was not found on PATH"
		}(),
		Fix: "Install OpenPeach globally or add its bin directory to PATH.",
	})

	checks = append(checks, checkResult{
		Name:   "Claude Code resolves and --version succeeds",
		Passed: claudeResolved,
		Detail: func() string {
			if claudeResolved {
				return fmt.Sprintf("%s %s %s", claudePath, brand.IconBullet, claudeVersionOutput)
			}
			return "claude was not found or --version failed"
		}(),
		Fix: "Install Claude Code and ensure `claude` is on PATH.",
	})

	checks = append(checks, checkResult{
		Name:   fmt.Sprintf("Claude Code >= %d.%d.%d", requiredClaudeMajor, requiredClaudeMinor, requiredClaudePatch),
		Passed: claudeVersionMet,
		Detail: func() string {
			if parsed[0] > 0 {
				return fmt.Sprintf("Detected %d.%d.%d", parsed[0], parsed[1], parsed[2])
			}
			return "Could not parse `claude --version`"
		}(),
		Fix: fmt.Sprintf("Upgrade Claude Code to %d.%d.%d or newer; older versions may ignore updatedToolOutput.",
			requiredClaudeMajor, requiredClaudeMinor, requiredClaudePatch),
	})

	// 4. .claude/ directory
	claudeDir := filepath.Join(cwd, ".claude")
	hasClaudeDir := false
	if info, err := os.Stat(claudeDir); err == nil && info.IsDir() {
		hasClaudeDir = true
	}
	checks = append(checks, checkResult{
		Name:   "Current directory has .claude/",
		Passed: hasClaudeDir,
		Detail: func() string {
			if hasClaudeDir {
				return claudeDir
			}
			return "Missing .claude/ in the current directory"
		}(),
		Fix: "Run `claude init` in this project or create a .claude/ directory.",
	})

	// 5. settings.json valid JSON
	settingsPath := filepath.Join(claudeDir, "settings.json")
	settingsValid := false
	var settingsData settingsFile
	if data, err := os.ReadFile(settingsPath); err == nil {
		if json.Unmarshal(data, &settingsData) == nil {
			settingsValid = true
		}
	}
	checks = append(checks, checkResult{
		Name:   ".claude/settings.json is valid JSON",
		Passed: settingsValid,
		Detail: func() string {
			if settingsValid {
				return settingsPath
			}
			return "Missing or invalid JSON settings file"
		}(),
		Fix: "Create a valid JSON file at .claude/settings.json.",
	})

	// 6. PostToolUse hook configured
	hookPassed := false
	if settingsValid && settingsData.Hooks != nil {
		for _, entry := range settingsData.Hooks.PostToolUse {
			if entry.Matcher != openpeachMatcher {
				continue
			}
			for _, hook := range entry.Hooks {
				if hook.Type == "command" && hook.Command == openpeachCommand {
					hookPassed = true
					break
				}
			}
		}
	}
	checks = append(checks, checkResult{
		Name:   "OpenPeach PostToolUse hook is configured",
		Passed: hookPassed,
		Detail: func() string {
			if hookPassed {
				return fmt.Sprintf("Matcher Bash|Read|Grep %s command peach hook posttooluse", brand.IconBullet)
			}
			return "Expected OpenPeach PostToolUse entry was not found"
		}(),
		Fix: "Run `peach connect` from the Claude Code project directory.",
	})

	// 7. peach and openpeach resolve on PATH
	openpeachPath, openpeachFound := resolveCommand("openpeach")
	checks = append(checks, checkResult{
		Name:   "peach and openpeach resolve on PATH",
		Passed: peachFound && openpeachFound,
		Detail: func() string {
			if peachFound && openpeachFound {
				return fmt.Sprintf("%s %s %s", peachPath, brand.IconBullet, openpeachPath)
			}
			return "peach or openpeach was not found on PATH"
		}(),
		Fix: "Install OpenPeach globally or add its npm bin directory to PATH.",
	})

	// 8. ~/.openpeach writable
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	openpeachDir := filepath.Join(home, ".openpeach")
	writable := checkWritable(openpeachDir)
	checks = append(checks, checkResult{
		Name:   "~/.openpeach/ is writable",
		Passed: writable,
		Detail: func() string {
			if writable {
				return openpeachDir
			}
			return fmt.Sprintf("Cannot write to %s", openpeachDir)
		}(),
		Fix: "Create ~/.openpeach and fix its ownership or permissions.",
	})

	return checks
}

func checkWritable(dir string) bool {
	probePath := filepath.Join(dir, fmt.Sprintf(".doctor-%d-%d", os.Getpid(), os.Getpid()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(probePath, nil, 0o644); err != nil {
		return false
	}
	os.Remove(probePath)
	return true
}

func stringsTrim(s string) string {
	// Strip whitespace and newlines
	result := s
	for len(result) > 0 && (result[len(result)-1] == '\n' || result[len(result)-1] == '\r' || result[len(result)-1] == ' ') {
		result = result[:len(result)-1]
	}
	return result
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check the local OpenPeach and Claude Code environment",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()
		checks := collectChecks(cwd)

		if flagJSON {
			passed := 0
			for _, c := range checks {
				if c.Passed {
					passed++
				}
			}
			out, _ := json.MarshalIndent(map[string]interface{}{
				"checks": checks,
				"summary": map[string]int{
					"passed": passed,
					"total":  len(checks),
				},
			}, "", "  ")
			fmt.Println(string(out))
			if passed != len(checks) {
				os.Exit(1)
			}
			return nil
		}

		passed := 0
		for _, check := range checks {
			if check.Passed {
				fmt.Println(brand.SuccessText(fmt.Sprintf("%s: %s", check.Name, check.Detail)))
				passed++
			} else {
				fmt.Println(brand.FormatError(fmt.Sprintf("%s: %s", check.Name, check.Detail), check.Fix))
			}
		}

		if passed == len(checks) {
			fmt.Println(brand.SuccessText("All checks passed — ready to use."))
		} else {
			fmt.Println(brand.WarningText(fmt.Sprintf("%d/%d checks passed", passed, len(checks))))
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	_ = runtime.GOOS
}