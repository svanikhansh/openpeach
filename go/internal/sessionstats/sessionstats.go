// Package sessionstats reads JSONL session logs from ~/.openpeach/sessions/
// and builds aggregated reports — today, last 7 days, prior 7 days, all time,
// by tool, and per-session summaries. This is a direct port of
// src/lib/session-stats.ts.
package sessionstats

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ── Types (mirror TS interfaces exactly) ───────────────────────────────────

// StatsPeriod is a count + total bucket for a time window.
type StatsPeriod struct {
	Sessions                         int     `json:"sessions"`
	Interventions                    int     `json:"interventions"`
	TokensSaved                      int     `json:"tokensSaved"`
	AverageTokensSavedPerIntervention float64 `json:"averageTokensSavedPerIntervention"`
}

// ToolStats holds intervention counts per tool (all-time + last 7 days).
type ToolStats struct {
	AllTime  ToolPeriod `json:"allTime"`
	Last7Days ToolPeriod `json:"last7Days"`
}

// ToolPeriod is the per-tool subset of StatsPeriod.
type ToolPeriod struct {
	Interventions int `json:"interventions"`
	TokensSaved   int `json:"tokensSaved"`
}

// SessionSummary describes one session log file.
type SessionSummary struct {
	SessionID        string `json:"sessionId"`
	DisplaySessionID string `json:"displaySessionId"`
	Date             string `json:"date"`
	Interventions    int    `json:"interventions"`
	TokensSaved      int    `json:"tokensSaved"`
	LatestTimestamp  string `json:"latestTimestamp"`
	FilePath         string `json:"filePath"`
	ModifiedAt       int64  `json:"modifiedAt"`
}

// SessionStatsReport is the full aggregation returned to callers.
type SessionStatsReport struct {
	AllTime   StatsPeriod              `json:"allTime"`
	Today     StatsPeriod              `json:"today"`
	Last7Days StatsPeriod              `json:"last7Days"`
	Prior7Days StatsPeriod             `json:"prior7Days"`
	ByTool    map[string]ToolStats     `json:"byTool"`
	Sessions  []SessionSummary         `json:"sessions"`
}

// ── Public API ─────────────────────────────────────────────────────────────

// GetSessionLogDir returns the directory where session JSONL files live.
func GetSessionLogDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".openpeach", "sessions")
	}
	return filepath.Join(home, ".openpeach", "sessions")
}

// FormatSessionID truncates long session IDs for display.
func FormatSessionID(sessionID string, length int) string {
	if len(sessionID) > length {
		return sessionID[:length] + "..."
	}
	return sessionID
}

// AggregateSessionStats builds the full report from live session data.
func AggregateSessionStats(now time.Time) SessionStatsReport {
	return AggregateSessionStatsFromDirectory(GetSessionLogDir(), now)
}

// AggregateSessionStatsFromDirectory builds the report from a given directory,
// useful for testing with fixture data.
func AggregateSessionStatsFromDirectory(dir string, now time.Time) SessionStatsReport {
	allTime := newPeriod()
	today := newPeriod()
	last7Days := newPeriod()
	prior7Days := newPeriod()
	byTool := make(map[string]ToolStats)
	var sessions []SessionSummary

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	sevenDaysAgo := now.Add(-7 * 24 * time.Hour)
	fourteenDaysAgo := now.Add(-14 * 24 * time.Hour)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return buildReport(allTime, today, last7Days, prior7Days, byTool, sessions)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}

		filePath := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		modifiedAt := int64(0)
		if err == nil {
			modifiedAt = info.ModTime().UnixMilli()
		}

		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		sessionID := strings.TrimSuffix(entry.Name(), ".jsonl")
		session := SessionSummary{
			SessionID:        sessionID,
			DisplaySessionID: FormatSessionID(sessionID, 12),
			Date:             time.UnixMilli(modifiedAt).UTC().Format("2006-01-02"),
			FilePath:         filePath,
			ModifiedAt:       modifiedAt,
		}

		latestTimestampMs := int64(math.MinInt64)

		for _, line := range strings.Split(string(content), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			var entryJSON struct {
				Timestamp          string  `json:"timestamp"`
				ToolName           string  `json:"tool_name"`
				TokensSavedEstimate float64 `json:"tokens_saved_estimate"`
			}
			if err := json.Unmarshal([]byte(line), &entryJSON); err != nil {
				continue
			}

			toolName := entryJSON.ToolName
			if toolName == "" {
				toolName = "Unknown"
			}

			tokensSaved := 0
			if !math.IsNaN(entryJSON.TokensSavedEstimate) && !math.IsInf(entryJSON.TokensSavedEstimate, 0) {
				tokensSaved = int(entryJSON.TokensSavedEstimate)
			}

		allTime.Interventions++
		allTime.TokensSaved += tokensSaved
		session.Interventions++
		session.TokensSaved += tokensSaved

		// Update tool stats in-place (not a copy)
		if existing, ok := byTool[toolName]; ok {
			existing.AllTime.Interventions++
			existing.AllTime.TokensSaved += tokensSaved
			byTool[toolName] = existing
		} else {
			byTool[toolName] = ToolStats{
				AllTime: ToolPeriod{Interventions: 1, TokensSaved: tokensSaved},
			}
		}

		if entryJSON.Timestamp != "" {
			t, err := time.Parse(time.RFC3339, entryJSON.Timestamp)
			if err == nil {
				tsMs := t.UnixMilli()
				if tsMs > latestTimestampMs {
					latestTimestampMs = tsMs
					session.LatestTimestamp = entryJSON.Timestamp
					session.Date = t.UTC().Format("2006-01-02")
				}

				if tsMs >= todayStart.UnixMilli() && tsMs <= now.UnixMilli() {
					addToPeriod(&today, tokensSaved)
				}
				if tsMs >= sevenDaysAgo.UnixMilli() && tsMs <= now.UnixMilli() {
					addToPeriod(&last7Days, tokensSaved)
					if existing, ok := byTool[toolName]; ok {
						existing.Last7Days.Interventions++
						existing.Last7Days.TokensSaved += tokensSaved
						byTool[toolName] = existing
					}
				} else if tsMs >= fourteenDaysAgo.UnixMilli() && tsMs < sevenDaysAgo.UnixMilli() {
					addToPeriod(&prior7Days, tokensSaved)
				}
			}
		}
		}

		if modifiedAt > 0 && session.LatestTimestamp == "" {
			session.Date = time.UnixMilli(modifiedAt).UTC().Format("2006-01-02")
		}
		sessions = append(sessions, session)
	}

	allTime.Sessions = len(entries)
	today.Sessions = countSessionsInPeriod(sessions, todayStart, now)
	last7Days.Sessions = countSessionsInPeriod(sessions, sevenDaysAgo, now)
	prior7Days.Sessions = countSessionsInPeriod(sessions, fourteenDaysAgo, sevenDaysAgo.Add(-time.Millisecond))

	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].ModifiedAt != sessions[j].ModifiedAt {
			return sessions[i].ModifiedAt > sessions[j].ModifiedAt
		}
		return sessions[i].SessionID < sessions[j].SessionID
	})

	return buildReport(allTime, today, last7Days, prior7Days, byTool, sessions)
}

// ── Helpers ────────────────────────────────────────────────────────────────

func newPeriod() StatsPeriod {
	return StatsPeriod{}
}

func addToPeriod(p *StatsPeriod, tokensSaved int) {
	p.Interventions++
	p.TokensSaved += tokensSaved
}

func countSessionsInPeriod(sessions []SessionSummary, start, end time.Time) int {
	count := 0
	for _, s := range sessions {
		if s.Interventions == 0 {
			continue
		}
		tsMs := s.ModifiedAt
		if s.LatestTimestamp != "" {
			t, err := time.Parse(time.RFC3339, s.LatestTimestamp)
			if err == nil {
				tsMs = t.UnixMilli()
			}
		}
		if tsMs >= start.UnixMilli() && tsMs <= end.UnixMilli() {
			count++
		}
	}
	return count
}

func buildReport(
	allTime, today, last7Days, prior7Days StatsPeriod,
	byTool map[string]ToolStats,
	sessions []SessionSummary,
) SessionStatsReport {
	allTime.AverageTokensSavedPerIntervention = avg(allTime.TokensSaved, allTime.Interventions)
	today.AverageTokensSavedPerIntervention = avg(today.TokensSaved, today.Interventions)
	last7Days.AverageTokensSavedPerIntervention = avg(last7Days.TokensSaved, last7Days.Interventions)
	prior7Days.AverageTokensSavedPerIntervention = avg(prior7Days.TokensSaved, prior7Days.Interventions)

	// Sort byTool keys for consistent JSON output
	sortedTools := make(map[string]ToolStats)
	keys := make([]string, 0, len(byTool))
	for k := range byTool {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		sortedTools[k] = byTool[k]
	}

	return SessionStatsReport{
		AllTime:   allTime,
		Today:     today,
		Last7Days: last7Days,
		Prior7Days: prior7Days,
		ByTool:    sortedTools,
		Sessions:  sessions,
	}
}

func avg(total, count int) float64 {
	if count == 0 {
		return 0
	}
	v := float64(total) / float64(count)
	// Round to 2 decimal places, matching TS .toFixed(2)
	s := strconv.FormatFloat(v, 'f', 2, 64)
	f, _ := strconv.ParseFloat(s, 64)
	return f
}