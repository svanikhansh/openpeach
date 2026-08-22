package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
)

type disconnectResult struct {
	Disconnected bool   `json:"disconnected"`
	RemovedHooks int    `json:"removedHooks"`
	Message      string `json:"message"`
}

func disconnectProject(cwd string) (disconnectResult, error) {
	settingsPath := filepath.Join(cwd, ".claude", "settings.json")

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return disconnectResult{
			Disconnected: false,
			RemovedHooks: 0,
			Message:      "OpenPeach hook is not connected in this project (settings.json was not found or is invalid).",
		}, nil
	}

	// Parse as raw map to preserve unknown top-level keys (permissions, etc.)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return disconnectResult{
			Disconnected: false, RemovedHooks: 0,
			Message: "OpenPeach hook is not connected in this project (settings.json was not found or is invalid).",
		}, nil
	}

	// Extract and modify hooks structure while keeping everything else intact
	hooksRaw, hasHooks := raw["hooks"]
	if !hasHooks {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project."}, nil
	}

	// Parse hooks as a generic map to preserve all keys (PreToolUse, etc.)
	var hooksMap map[string]json.RawMessage
	if err := json.Unmarshal(hooksRaw, &hooksMap); err != nil {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project (settings.json was not found or is invalid)."}, nil
	}

	ptuRaw, hasPTU := hooksMap["PostToolUse"]
	if !hasPTU {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project."}, nil
	}

	var postToolUse []postToolUseEntry
	if err := json.Unmarshal(ptuRaw, &postToolUse); err != nil {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project (settings.json was not found or is invalid)."}, nil
	}

	if len(postToolUse) == 0 {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project."}, nil
	}

	removedHooks := 0
	var nextPostToolUse []postToolUseEntry

	for _, entry := range postToolUse {
		if entry.Matcher != openpeachMatcher {
			nextPostToolUse = append(nextPostToolUse, entry)
			continue
		}

		var remaining []hookSpec
		for _, hook := range entry.Hooks {
			if hook.Type == "command" && hook.Command == openpeachCommand {
				removedHooks++
			} else {
				remaining = append(remaining, hook)
			}
		}

		if len(remaining) > 0 {
			nextPostToolUse = append(nextPostToolUse, postToolUseEntry{
				Matcher: entry.Matcher,
				Hooks:   remaining,
			})
		}
	}

	if removedHooks == 0 {
		return disconnectResult{Disconnected: false, RemovedHooks: 0, Message: "OpenPeach hook is not connected in this project."}, nil
	}

	// Rebuild PostToolUse and put it back, preserving all other hooks keys
	newPTU, err := json.Marshal(nextPostToolUse)
	if err != nil {
		return disconnectResult{}, fmt.Errorf("marshal PostToolUse: %w", err)
	}
	hooksMap["PostToolUse"] = newPTU
	newHooks, err := json.Marshal(hooksMap)
	if err != nil {
		return disconnectResult{}, fmt.Errorf("marshal hooks: %w", err)
	}
	raw["hooks"] = newHooks

	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return disconnectResult{}, fmt.Errorf("marshal settings: %w", err)
	}
	if err := os.WriteFile(settingsPath, out, 0o644); err != nil {
		return disconnectResult{}, fmt.Errorf("write settings: %w", err)
	}

	s := ""
	if removedHooks != 1 {
		s = "s"
	}
	return disconnectResult{
		Disconnected: true,
		RemovedHooks: removedHooks,
		Message:      fmt.Sprintf("Removed %d OpenPeach PostToolUse hook%s from %s.", removedHooks, s, settingsPath),
	}, nil
}

var disconnectCmd = &cobra.Command{
	Use:   "disconnect",
	Short: "Disconnect OpenPeach hooks from the current project",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()
		result, _ := disconnectProject(cwd)

		if flagJSON {
			out, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(out))
			return nil
		}

		if result.Disconnected {
			fmt.Println(brand.BoldSuccess(result.Message))
			fmt.Println(brand.IndentText("Matcher: " + openpeachMatcher))
			fmt.Println(brand.IndentText("Command: " + openpeachCommand))
		} else {
			fmt.Println(brand.WarningText(result.Message))
		}
		return nil
	},
}