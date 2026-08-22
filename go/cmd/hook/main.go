// hook handles the PostToolUse hook invocation from Claude Code.
// It reads a JSON payload from stdin, truncates long tool output, logs the
// intervention, and emits the updated output on stdout.
//
// Usage (invoked by Claude Code):
//
//	echo '<posttooluse-json>' | peach hook posttooluse
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/svanikhansh/OpenPeach/go/truncate"
)

const maxPayloadSize = 10 * 1024 * 1024 // 10 MB

type postToolUsePayload struct {
	SessionID    string         `json:"session_id"`
	ToolName     string         `json:"tool_name"`
	ToolInput    map[string]any `json:"tool_input"`
	ToolResponse *struct {
		Stdout string `json:"stdout,omitempty"`
		Stderr string `json:"stderr,omitempty"`
		Output string `json:"output,omitempty"`
	} `json:"tool_response"`
	CWD string `json:"cwd"`
}

func (p *postToolUsePayload) getOutput() string {
	if p.ToolResponse == nil {
		return ""
	}
	if p.ToolResponse.Output != "" {
		return p.ToolResponse.Output
	}
	if p.ToolResponse.Stdout != "" {
		return p.ToolResponse.Stdout
	}
	return p.ToolResponse.Stderr
}

type logEntry struct {
	Timestamp          string `json:"timestamp"`
	ToolName           string `json:"tool_name"`
	OriginalChars      int    `json:"original_chars"`
	TruncatedChars     int    `json:"truncated_chars"`
	TokensSavedEstimate int   `json:"tokens_saved_estimate"`
	Tier               string `json:"tier"`
}

type hookOutput struct {
	HookSpecificOutput hookSpecificOutput `json:"hookSpecificOutput"`
}

type hookSpecificOutput struct {
	HookEventName     string `json:"hookEventName"`
	UpdatedToolOutput string `json:"updatedToolOutput"`
}

func sessionLogDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".openpeach", "sessions")
	}
	return filepath.Join(home, ".openpeach", "sessions")
}

func sanitizeSessionID(sessionID string) string {
	// Only allow alphanumeric, dash, underscore to prevent path traversal
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, sessionID)
}

func sessionLogPath(sessionID string) string {
	return filepath.Join(sessionLogDir(), sanitizeSessionID(sessionID)+".jsonl")
}

func appendLogEntry(sessionID string, entry logEntry) error {
	logDir := sessionLogDir()
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", logDir, err)
	}

	f, err := os.OpenFile(sessionLogPath(sessionID), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal entry: %w", err)
	}
	data = append(data, '\n')

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write entry: %w", err)
	}
	return nil
}

func main() {
	// Read JSON payload from stdin with size limit to prevent OOM
	limitedReader := io.LimitReader(os.Stdin, maxPayloadSize+1)
	payload, err := io.ReadAll(limitedReader)
	if err != nil {
		os.Exit(0) // silent — don't break Claude Code
	}
	if len(payload) > maxPayloadSize {
		os.Exit(0)
	}

	trimmed := strings.TrimSpace(string(payload))
	if trimmed == "" {
		os.Exit(0)
	}

	var data postToolUsePayload
	if err := json.Unmarshal(payload, &data); err != nil {
		os.Exit(0) // invalid JSON — don't break Claude Code
	}

	output := data.getOutput()
	if len(output) <= truncate.Threshold {
		os.Exit(0) // under threshold, no-op
	}

	result := truncate.TruncateOutput(output)
	if !result.WasTruncated() {
		os.Exit(0) // no actual truncation happened
	}

	// Log the intervention
	entry := logEntry{
		Timestamp:           time.Now().UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z"),
		ToolName:            data.ToolName,
		OriginalChars:       result.OriginalChars,
		TruncatedChars:      result.TruncatedChars,
		TokensSavedEstimate: result.TokensSaved(),
		Tier:                "free",
	}

	_ = appendLogEntry(data.SessionID, entry) // best-effort logging

	// Emit updated output for Claude Code
	response := hookOutput{
		HookSpecificOutput: hookSpecificOutput{
			HookEventName:     "PostToolUse",
			UpdatedToolOutput: result.Truncated,
		},
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(response); err != nil {
		os.Exit(0)
	}
}