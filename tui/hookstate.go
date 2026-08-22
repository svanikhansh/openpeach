package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	ourMatcher = "Bash|Read|Grep"
	ourCommand = "peach hook posttooluse"
)

type settingsFile struct {
	Hooks *struct {
		PostToolUse []struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"PostToolUse"`
	} `json:"hooks"`
}

type hookState struct {
	ProjectPath     string
	IsConnected     bool
	CurrentSessionID string
	Loading         bool
}

// findProjectDir walks up from cwd looking for a .claude directory
// (mirrors useHookState's detection, max 50 levels, symlink-cycle safe).
func findProjectDir(cwd string) string {
	current := cwd
	for depth := 0; depth < 50; depth++ {
		if info, err := os.Stat(filepath.Join(current, ".claude")); err == nil && info.IsDir() {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	if filepath.Base(cwd) == ".claude" {
		return filepath.Dir(cwd)
	}
	return ""
}

func isConnected(projectDir string) bool {
	if projectDir == "" {
		return false
	}
	content, err := os.ReadFile(filepath.Join(projectDir, ".claude", "settings.json"))
	if err != nil {
		return false
	}
	var settings settingsFile
	if json.Unmarshal(content, &settings) != nil {
		return false
	}
	if settings.Hooks == nil {
		return false
	}
	for _, entry := range settings.Hooks.PostToolUse {
		if entry.Matcher != ourMatcher {
			continue
		}
		for _, hook := range entry.Hooks {
			if hook.Type == "command" && hook.Command == ourCommand {
				return true
			}
		}
	}
	return false
}

// loadHookState detects the project, connection state, and current session.
func loadHookState(cwd string) hookState {
	state := hookState{Loading: true}
	state.ProjectPath = findProjectDir(cwd)
	state.IsConnected = isConnected(state.ProjectPath)
	state.CurrentSessionID = latestSessionID(sessionLogDir())
	state.Loading = false
	return state
}

func sessionLogDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".openpeach", "sessions")
	}
	return filepath.Join(home, ".openpeach", "sessions")
}

// latestSessionID returns the newest *.jsonl session log basename, or "".
func latestSessionID(dir string) string {
	files, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var latestName string
	var latestTime time.Time
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".jsonl") {
			continue
		}
		info, err := file.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(latestTime) {
			latestTime = info.ModTime()
			latestName = file.Name()
		}
	}
	if latestName == "" {
		return ""
	}
	return strings.TrimSuffix(latestName, ".jsonl")
}

type gitInfo struct {
	Branch string
	Dirty  bool
	Cwd    string
}

// getGitInfo runs git for the branch and dirty state; failures fall back to
// "unknown" / false (not a git repo).
func getGitInfo(cwd string) gitInfo {
	info := gitInfo{Branch: "unknown", Cwd: cwd}
	branchCmd := exec.Command("git", "branch", "--show-current")
	branchCmd.Dir = cwd
	if branch, err := branchCmd.Output(); err == nil {
		info.Branch = strings.TrimSpace(string(branch))
	}
	statusCmd := exec.Command("git", "status", "--porcelain")
	statusCmd.Dir = cwd
	if status, err := statusCmd.Output(); err == nil {
		info.Dirty = len(strings.TrimSpace(string(status))) > 0
	}
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(cwd, home) {
		info.Cwd = "~" + strings.TrimPrefix(cwd, home)
	}
	return info
}

// execPeach runs a peach CLI command and returns its combined output.
func execPeach(args ...string) (string, error) {
	cmd := exec.Command("peach", args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
