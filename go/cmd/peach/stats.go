package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
	"github.com/svanikhansh/OpenPeach/go/internal/sessionstats"
)

func formatNumber(n int) string {
	// Simple locale-style formatting
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, byte(c))
	}
	return string(result)
}

func renderStatsTable(report sessionstats.SessionStatsReport) string {
	var b strings.Builder
	b.WriteString("Metric                              All-time       Last 7 days\n")
	b.WriteString("----------------------------------  -------------  -------------\n")

	fmt.Fprintf(&b, "Sessions                            %13s  %13s\n",
		padLeft(formatNumber(report.AllTime.Sessions), 13),
		padLeft(formatNumber(report.Last7Days.Sessions), 13))
	fmt.Fprintf(&b, "Interventions                      %13s  %13s\n",
		padLeft(formatNumber(report.AllTime.Interventions), 13),
		padLeft(formatNumber(report.Last7Days.Interventions), 13))
	fmt.Fprintf(&b, "Tokens saved                       %13s  %13s\n",
		padLeft(formatNumber(report.AllTime.TokensSaved), 13),
		padLeft(formatNumber(report.Last7Days.TokensSaved), 13))
	fmt.Fprintf(&b, "Average tokens saved/intervention  %13s  %13s\n",
		padLeft(fmt.Sprintf("%.2f", report.AllTime.AverageTokensSavedPerIntervention), 13),
		padLeft(fmt.Sprintf("%.2f", report.Last7Days.AverageTokensSavedPerIntervention), 13))

	b.WriteString("\n")
	b.WriteString("By tool                            All-time       Last 7 days\n")
	b.WriteString("----------------------------------  -------------  -------------\n")

	toolNames := sortedKeys(report.ByTool)
	if len(toolNames) == 0 {
		b.WriteString("No tool interventions recorded.\n")
	} else {
		for _, toolName := range toolNames {
			tool := report.ByTool[toolName]
			entry := fmt.Sprintf("%s interventions / %s tokens",
				formatNumber(tool.AllTime.Interventions),
				formatNumber(tool.AllTime.TokensSaved))
			entry7 := fmt.Sprintf("%s interventions / %s tokens",
				formatNumber(tool.Last7Days.Interventions),
				formatNumber(tool.Last7Days.TokensSaved))
			fmt.Fprintf(&b, "%-34s  %-13s  %s\n", toolName, entry, entry7)
		}
	}

	return b.String()
}

func renderSessionsTable(sessions []sessionstats.SessionSummary, limit int) string {
	if len(sessions) == 0 {
		return "No sessions recorded yet."
	}

	selected := sessions
	if len(selected) > limit {
		selected = selected[:limit]
	}

	var b strings.Builder
	b.WriteString("Session ID                 Date          Interventions  Tokens saved\n")
	b.WriteString("-------------------------  ------------  -------------  ------------\n")

	for _, s := range selected {
		fmt.Fprintf(&b, "%-25s  %-12s  %13s  %12s\n",
			s.DisplaySessionID,
			s.Date,
			padLeft(formatNumber(s.Interventions), 13),
			padLeft(formatNumber(s.TokensSaved), 12))
	}

	return b.String()
}

func padLeft(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(" ", n-len(s)) + s
}

func sortedKeys(m map[string]sessionstats.ToolStats) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Already sorted in report, but be defensive
	return keys
}

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show aggregate session statistics",
	RunE: func(cmd *cobra.Command, args []string) error {
		report := sessionstats.AggregateSessionStats(time.Now())

		if flagJSON {
			out, _ := json.MarshalIndent(report, "", "  ")
			fmt.Println(string(out))
			return nil
		}

		if report.AllTime.Sessions == 0 {
			fmt.Println(brand.MutedText("No sessions recorded yet. Run `peach connect` in a project to get started."))
			return nil
		}

		fmt.Println(brand.PrimaryText("OpenPeach Session Statistics"))
		fmt.Println(brand.PrimaryText("============================"))
		fmt.Println()
		fmt.Print(renderStatsTable(report))

		return nil
	},
}

var sessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "List recent intervention sessions",
	RunE: func(cmd *cobra.Command, args []string) error {
		limitStr, _ := cmd.Flags().GetString("limit")
		limit := 10
		if limitStr != "" {
			var err error
			_, err = fmt.Sscanf(limitStr, "%d", &limit)
			if err != nil || limit < 1 {
				fmt.Println(brand.FormatError("Invalid --limit value.", "Provide a positive integer, e.g. --limit 5."))
				return nil
			}
		}

		report := sessionstats.AggregateSessionStats(time.Now())

		if flagJSON {
			selected := report.Sessions
			if len(selected) > limit {
				selected = selected[:limit]
			}
			out, _ := json.MarshalIndent(map[string]interface{}{
				"limit":    limit,
				"sessions": selected,
			}, "", "  ")
			fmt.Println(string(out))
			return nil
		}

		fmt.Println(renderSessionsTable(report.Sessions, limit))
		return nil
	},
}

func init() {
	sessionsCmd.Flags().String("limit", "10", "Maximum sessions to list")
}