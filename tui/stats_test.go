package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeFixture builds a temp session-log dir with controlled mtimes so the
// aggregation math is fully deterministic.
func writeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	write := func(name, content string, mtime time.Time) {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}

	write("aaa.jsonl",
		`{"timestamp":"2026-08-22T10:00:00.000Z","tool_name":"Bash","tokens_saved_estimate":120}
{"timestamp":"2026-08-21T10:00:00.000Z","tool_name":"Read","tokens_saved_estimate":30}
`,
		now.Add(-2*time.Hour))
	write("bbb.jsonl",
		`{"timestamp":"2026-08-10T10:00:00.000Z","tool_name":"Grep","tokens_saved_estimate":80}
`,
		now.Add(-12*24*time.Hour))

	return dir
}

func TestAggregatePeriods(t *testing.T) {
	dir := writeFixture(t)
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	report := aggregateSessionStatsFromDirectory(dir, now)

	if report.AllTime.Interventions != 3 {
		t.Errorf("allTime interventions = %d, want 3", report.AllTime.Interventions)
	}
	if report.AllTime.TokensSaved != 230 {
		t.Errorf("allTime tokens = %d, want 230", report.AllTime.TokensSaved)
	}
	if report.AllTime.Sessions != 2 {
		t.Errorf("allTime sessions = %d, want 2", report.AllTime.Sessions)
	}
	if report.AllTime.Average != 76.67 {
		t.Errorf("allTime average = %v, want 76.67", report.AllTime.Average)
	}
	if report.Today.Interventions != 1 || report.Today.TokensSaved != 120 {
		t.Errorf("today = %d/%d, want 1/120", report.Today.Interventions, report.Today.TokensSaved)
	}
	if report.Last7.Interventions != 2 || report.Last7.TokensSaved != 150 {
		t.Errorf("last7 = %d/%d, want 2/150", report.Last7.Interventions, report.Last7.TokensSaved)
	}
	if report.Prior7.Interventions != 1 || report.Prior7.TokensSaved != 80 {
		t.Errorf("prior7 = %d/%d, want 1/80", report.Prior7.Interventions, report.Prior7.TokensSaved)
	}
}

func TestAggregateSessionsSorted(t *testing.T) {
	dir := writeFixture(t)
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	report := aggregateSessionStatsFromDirectory(dir, now)

	if len(report.Sessions) != 2 {
		t.Fatalf("sessions = %d, want 2", len(report.Sessions))
	}
	// Newest mtime first.
	if report.Sessions[0].SessionID != "aaa" {
		t.Errorf("first session = %s, want aaa", report.Sessions[0].SessionID)
	}
	if report.Sessions[0].Interventions != 2 || report.Sessions[0].TokensSaved != 150 {
		t.Errorf("aaa session totals = %d/%d, want 2/150", report.Sessions[0].Interventions, report.Sessions[0].TokensSaved)
	}
	if report.Sessions[1].SessionID != "bbb" {
		t.Errorf("second session = %s, want bbb", report.Sessions[1].SessionID)
	}
	if report.Sessions[1].Date != "2026-08-10" {
		t.Errorf("bbb date = %s, want 2026-08-10", report.Sessions[1].Date)
	}
}

func TestAggregateByTool(t *testing.T) {
	dir := writeFixture(t)
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	report := aggregateSessionStatsFromDirectory(dir, now)

	for tool, want := range map[string][2]int{"Bash": {1, 120}, "Read": {1, 30}, "Grep": {1, 80}} {
		stats, ok := report.ByTool[tool]
		if !ok {
			t.Errorf("missing tool %s", tool)
			continue
		}
		if stats.AllTime.Interventions != want[0] || stats.AllTime.TokensSaved != want[1] {
			t.Errorf("tool %s allTime = %d/%d, want %d/%d", tool, stats.AllTime.Interventions, stats.AllTime.TokensSaved, want[0], want[1])
		}
	}
}

func TestAggregateEmptyDir(t *testing.T) {
	report := aggregateSessionStatsFromDirectory(t.TempDir(), time.Now())
	if report.AllTime.Interventions != 0 || report.AllTime.Sessions != 0 {
		t.Errorf("empty dir should produce zero stats, got %+v", report.AllTime)
	}
	if len(report.Sessions) != 0 {
		t.Errorf("empty dir should have no sessions, got %d", len(report.Sessions))
	}
}

func TestFormatSessionID(t *testing.T) {
	if got := formatSessionID("abcdefghijklmnop", 12); got != "abcdefghijkl..." {
		t.Errorf("formatSessionID = %q, want truncated", got)
	}
	if got := formatSessionID("short", 12); got != "short" {
		t.Errorf("formatSessionID = %q, want unchanged", got)
	}
}
