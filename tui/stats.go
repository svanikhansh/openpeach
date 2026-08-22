package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type period struct {
	Sessions      int
	Interventions int
	TokensSaved   int
	Average       float64
}

type sessionSummary struct {
	SessionID       string
	DisplayID       string
	Date            string
	Interventions   int
	TokensSaved     int
	LatestTimestamp string
	FilePath        string
	ModifiedAt      time.Time
}

type toolStats struct {
	AllTime    period
	Last7Days  period
}

type statsReport struct {
	AllTime   period
	Today     period
	Last7     period
	Prior7    period
	ByTool    map[string]toolStats
	Sessions  []sessionSummary
}

type logEntry struct {
	Timestamp          string  `json:"timestamp"`
	ToolName           string  `json:"tool_name"`
	TokensSavedEstimate float64 `json:"tokens_saved_estimate"`
}

func newPeriod() period { return period{} }

// aggregateSessionStatsFromDirectory mirrors aggregateSessionStatsFromDirectory
// in src/lib/session-stats.ts. Entries without a parseable timestamp still
// count toward allTime and the session totals.
func aggregateSessionStatsFromDirectory(sessionLogDir string, now time.Time) statsReport {
	report := statsReport{ByTool: map[string]toolStats{}}
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	sevenDaysAgo := now.Add(-7 * 24 * time.Hour)
	fourteenDaysAgo := now.Add(-14 * 24 * time.Hour)

	files, err := os.ReadDir(sessionLogDir)
	if err != nil {
		return report
	}

	for _, file := range files {
		name := file.Name()
		if !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		filePath := filepath.Join(sessionLogDir, name)
		info, err := file.Info()
		if err != nil {
			continue
		}
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		sessionID := strings.TrimSuffix(name, ".jsonl")
		session := sessionSummary{
			SessionID:  sessionID,
			DisplayID:  formatSessionID(sessionID, 12),
			ModifiedAt: info.ModTime(),
			FilePath:   filePath,
		}

		var latestMs int64
		for _, line := range strings.Split(string(content), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var entry logEntry
			if json.Unmarshal([]byte(line), &entry) != nil {
				continue
			}
			tokens := int(entry.TokensSavedEstimate)
			report.AllTime.Interventions++
			report.AllTime.TokensSaved += tokens
			session.Interventions++
			session.TokensSaved += tokens

			ts, err := time.Parse(time.RFC3339, entry.Timestamp)
			if err == nil {
				if ts.UnixMilli() > latestMs {
					latestMs = ts.UnixMilli()
					session.LatestTimestamp = entry.Timestamp
					session.Date = ts.Format("2006-01-02")
				}
				if !ts.Before(todayStart) && !ts.After(now) {
					report.Today.Interventions++
					report.Today.TokensSaved += tokens
				}
				if !ts.Before(sevenDaysAgo) && !ts.After(now) {
					report.Last7.Interventions++
					report.Last7.TokensSaved += tokens
				} else if !ts.Before(fourteenDaysAgo) && ts.Before(sevenDaysAgo) {
					report.Prior7.Interventions++
					report.Prior7.TokensSaved += tokens
				}
				tool := entry.ToolName
				if tool == "" {
					tool = "Unknown"
				}
				stats := report.ByTool[tool]
				stats.AllTime.Interventions++
				stats.AllTime.TokensSaved += tokens
				if !ts.Before(sevenDaysAgo) && !ts.After(now) {
					stats.Last7Days.Interventions++
					stats.Last7Days.TokensSaved += tokens
				}
				report.ByTool[tool] = stats
			}
		}

		if session.Date == "" {
			session.Date = session.ModifiedAt.Format("2006-01-02")
		}
		report.Sessions = append(report.Sessions, session)
	}

	report.AllTime.Sessions = len(files)
	report.Today.Sessions = countSessionsInPeriod(report.Sessions, todayStart, now)
	report.Last7.Sessions = countSessionsInPeriod(report.Sessions, sevenDaysAgo, now)
	report.Prior7.Sessions = countSessionsInPeriod(report.Sessions, fourteenDaysAgo, sevenDaysAgo.Add(-time.Nanosecond))

	sort.Slice(report.Sessions, func(i, j int) bool {
		if report.Sessions[i].ModifiedAt.Equal(report.Sessions[j].ModifiedAt) {
			return report.Sessions[i].SessionID > report.Sessions[j].SessionID
		}
		return report.Sessions[i].ModifiedAt.After(report.Sessions[j].ModifiedAt)
	})

	report.AllTime.Average = average(report.AllTime.TokensSaved, report.AllTime.Interventions)
	report.Today.Average = average(report.Today.TokensSaved, report.Today.Interventions)
	report.Last7.Average = average(report.Last7.TokensSaved, report.Last7.Interventions)
	report.Prior7.Average = average(report.Prior7.TokensSaved, report.Prior7.Interventions)

	return report
}

func countSessionsInPeriod(sessions []sessionSummary, start, end time.Time) int {
	count := 0
	for _, session := range sessions {
		if session.Interventions == 0 {
			continue
		}
		var ts time.Time
		if session.LatestTimestamp != "" {
			if parsed, err := time.Parse(time.RFC3339, session.LatestTimestamp); err == nil {
				ts = parsed
			}
		}
		if ts.IsZero() {
			ts = session.ModifiedAt
		}
		if !ts.Before(start) && !ts.After(end) {
			count++
		}
	}
	return count
}

func average(total, count int) float64 {
	if count == 0 {
		return 0
	}
	value := float64(total) / float64(count)
	return float64(int(value*100+0.5)) / 100 // round to 2 decimals
}

func formatSessionID(sessionID string, length int) string {
	if len(sessionID) > length {
		return sessionID[:length] + "..."
	}
	return sessionID
}
