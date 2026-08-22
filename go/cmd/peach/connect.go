package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
)

const (
	openpeachMatcher = "Bash|Read|Grep"
	openpeachCommand = "peach hook posttooluse"
)

type settingsFile struct {
	Hooks *struct {
		PostToolUse []postToolUseEntry `json:"PostToolUse,omitempty"`
	} `json:"hooks,omitempty"`
}

type postToolUseEntry struct {
	Matcher string     `json:"matcher"`
	Hooks   []hookSpec `json:"hooks"`
}

type hookSpec struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type connectResult struct {
	Connected        bool   `json:"connected"`
	AlreadyConnected bool   `json:"alreadyConnected"`
	Message          string `json:"message"`
}

func connectProject(cwd string) (connectResult, error) {
	claudeDir := filepath.Join(cwd, ".claude")
	settingsPath := filepath.Join(claudeDir, "settings.json")

	info, err := os.Stat(claudeDir)
	if err != nil || !info.IsDir() {
		return connectResult{
			Connected:        false,
			AlreadyConnected: false,
			Message:          "No .claude directory found. Run `claude init` or create .claude/ first.",
		}, nil
	}

	var settings settingsFile
	data, err := os.ReadFile(settingsPath)
	if err == nil {
		if err := json.Unmarshal(data, &settings); err != nil {
			settings = settingsFile{}
		}
	}

	if settings.Hooks == nil {
		settings.Hooks = &struct {
			PostToolUse []postToolUseEntry `json:"PostToolUse,omitempty"`
		}{}
	}

	var existing *postToolUseEntry
	for i := range settings.Hooks.PostToolUse {
		if settings.Hooks.PostToolUse[i].Matcher == openpeachMatcher {
			existing = &settings.Hooks.PostToolUse[i]
			break
		}
	}

	if existing != nil {
		for _, hook := range existing.Hooks {
			if hook.Type == "command" && hook.Command == openpeachCommand {
				return connectResult{
					Connected:        true,
					AlreadyConnected: true,
					Message:          "OpenPeach hook is already connected in this project.",
				}, nil
			}
		}
	}

	if existing != nil {
		existing.Hooks = append(existing.Hooks, hookSpec{Type: "command", Command: openpeachCommand})
	} else {
		settings.Hooks.PostToolUse = append(settings.Hooks.PostToolUse, postToolUseEntry{
			Matcher: openpeachMatcher,
			Hooks:   []hookSpec{{Type: "command", Command: openpeachCommand}},
		})
	}

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return connectResult{}, fmt.Errorf("marshal settings: %w", err)
	}

	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		return connectResult{}, fmt.Errorf("mkdir .claude: %w", err)
	}
	if err := os.WriteFile(settingsPath, out, 0o644); err != nil {
		return connectResult{}, fmt.Errorf("write settings: %w", err)
	}

	return connectResult{
		Connected:        true,
		AlreadyConnected: false,
		Message:          "OpenPeach hook connected successfully. Start Claude Code to activate it.",
	}, nil
}

func isFirstRun() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return true
	}
	_, err = os.Stat(filepath.Join(home, ".openpeach"))
	return os.IsNotExist(err)
}

func markFirstRunComplete() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	os.MkdirAll(filepath.Join(home, ".openpeach"), 0o755)
}

var connectCmd = &cobra.Command{
	Use:   "connect",
	Short: "Connect OpenPeach hooks to the current project",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()
		result, err := connectProject(cwd)
		if err != nil {
			failure := connectResult{
				Connected: false, AlreadyConnected: false,
				Message: "Failed to update .claude/settings.json.",
			}
			if flagJSON {
				out, _ := json.MarshalIndent(failure, "", "  ")
				fmt.Println(string(out))
			} else {
				fmt.Println(brand.FormatError(failure.Message, "Check the file permissions and try again."))
			}
			os.Exit(1)
		}

		if !result.Connected {
			if flagJSON {
				out, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(out))
			} else {
				fmt.Println(brand.FormatError("No .claude directory found.", "Run `claude init` or create .claude/ first."))
			}
			os.Exit(1)
		}

		if flagJSON {
			out, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(out))
			return nil
		}

		if result.AlreadyConnected {
			fmt.Println(brand.ConnectedText(result.Message))
		} else {
			fmt.Println(brand.BoldSuccess(result.Message))
		}
		fmt.Println(brand.IndentText("Matcher: " + openpeachMatcher))
		fmt.Println(brand.IndentText("Command: " + openpeachCommand))
		fmt.Println(brand.IndentText("Scope: Project-level (.claude/settings.json)"))

		if isFirstRun() {
			markFirstRunComplete()
			fmt.Println()
			fmt.Println(brand.MutedText(brand.IconBullet + " First run: the hook is now watching Bash, Read, and Grep output in this project."))
			fmt.Println(brand.MutedText(brand.IconBullet + " Next: run `peach doctor` to verify, then `peach stats` after some usage."))
		}
		return nil
	},
}