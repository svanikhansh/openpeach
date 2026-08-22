package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
	"github.com/svanikhansh/OpenPeach/go/internal/credentials"
	"github.com/svanikhansh/OpenPeach/go/internal/sessionstats"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Create local placeholder credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := credentials.CreateLocalCredentials()
		if err != nil {
			fmt.Println(brand.FormatError("Failed to create credentials.", err.Error()))
			return nil
		}
		fmt.Println(brand.BoldSuccess("Local-only placeholder credentials created."))
		fmt.Println(brand.MutedText("This is not real authentication and the token is not a security boundary."))
		fmt.Println(brand.MutedText(fmt.Sprintf("Tier: %s", creds.Tier)))
		fmt.Println(brand.MutedText(fmt.Sprintf("Created: %s", creds.CreatedAt)))
		return nil
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove local placeholder credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		removed, err := credentials.RemoveLocalCredentials()
		if err != nil {
			fmt.Println(brand.FormatError("Failed to remove credentials.", err.Error()))
			return nil
		}
		if removed {
			fmt.Println(brand.BoldSuccess("Local credentials removed."))
		} else {
			fmt.Println(brand.WarningText("No local credentials found."))
		}
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show local credential status",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := credentials.ReadLocalCredentials()
		if err != nil || creds == nil {
			fmt.Println(brand.DisconnectedText("Not logged in"))
			return nil
		}
		fmt.Println(brand.MutedText(fmt.Sprintf("Tier: %s", creds.Tier)))
		fmt.Println(brand.MutedText(fmt.Sprintf("Created: %s", creds.CreatedAt)))
		return nil
	},
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Generate a shareable savings report (md or json)",
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		outPath, _ := cmd.Flags().GetString("out")

		format = stringsTrim(format)
		if format != "md" && format != "json" {
			fmt.Println(brand.FormatError(
				fmt.Sprintf("Invalid --format value: %s.", format),
				"Use md or json, e.g. --format json.",
			))
			return nil
		}

		report := sessionstats.AggregateSessionStats(time.Now())

		var output string
		if format == "json" {
			out, _ := json.MarshalIndent(report, "", "  ")
			output = string(out)
		} else {
			output = renderMarkdown(report)
		}

		if outPath != "" {
			if err := os.WriteFile(outPath, []byte(output+"\n"), 0o644); err != nil {
				fmt.Println(brand.FormatError(
					fmt.Sprintf("Unable to write %s.", outPath),
					"Check the path and permissions and try again.",
				))
				return nil
			}
			fmt.Println(brand.BoldSuccess(fmt.Sprintf("Saved %s report to %s.", format, outPath)))
			return nil
		}

		fmt.Println(output)
		return nil
	},
}

func renderMarkdown(report sessionstats.SessionStatsReport) string {
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	var b stringsBuilder
	b.write("# OpenPeach savings report\n\n")
	b.write(fmt.Sprintf("Generated: %s\n\n", now))
	b.write("## All-time\n")
	b.write(fmt.Sprintf("- Sessions: %d\n", report.AllTime.Sessions))
	b.write(fmt.Sprintf("- Interventions: %d\n", report.AllTime.Interventions))
	b.write(fmt.Sprintf("- Tokens saved: %d\n", report.AllTime.TokensSaved))
	b.write(fmt.Sprintf("- Average tokens saved per intervention: %.2f\n\n", report.AllTime.AverageTokensSavedPerIntervention))
	b.write("## Last 7 days\n")
	b.write(fmt.Sprintf("- Sessions: %d\n", report.Last7Days.Sessions))
	b.write(fmt.Sprintf("- Interventions: %d\n", report.Last7Days.Interventions))
	b.write(fmt.Sprintf("- Tokens saved: %d\n\n", report.Last7Days.TokensSaved))
	b.write("## By tool\n")
	toolNames := sortedKeys(report.ByTool)
	if len(toolNames) == 0 {
		b.write("No tool interventions recorded.\n")
	} else {
		b.write("| Tool | All-time interventions | All-time tokens saved | 7d interventions | 7d tokens saved |\n")
		b.write("|---|---|---|---|---|\n")
		for _, tn := range toolNames {
			tool := report.ByTool[tn]
			b.write(fmt.Sprintf("| %s | %d | %d | %d | %d |\n",
				tn, tool.AllTime.Interventions, tool.AllTime.TokensSaved,
				tool.Last7Days.Interventions, tool.Last7Days.TokensSaved))
		}
	}
	b.write("\n## Sessions\n")
	if len(report.Sessions) == 0 {
		b.write("No sessions recorded yet.\n")
	} else {
		b.write("| Session | Date | Interventions | Tokens saved |\n")
		b.write("|---|---|---|---|\n")
		for _, s := range report.Sessions {
			b.write(fmt.Sprintf("| %s | %s | %d | %d |\n", s.SessionID, s.Date, s.Interventions, s.TokensSaved))
		}
	}
	return b.String()
}

type stringsBuilder struct {
	parts []string
}

func (sb *stringsBuilder) write(s string) {
	sb.parts = append(sb.parts, s)
}

func (sb *stringsBuilder) String() string {
	result := ""
	for _, p := range sb.parts {
		result += p
	}
	return result
}

func init() {
	exportCmd.Flags().String("format", "md", "Output format: md or json")
	exportCmd.Flags().String("out", "", "Write the report to a file instead of stdout")
	_ = os.Getenv("HOME") // avoid unused import
	_ = filepath.Join("", "")
}