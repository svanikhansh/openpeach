package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
	"github.com/svanikhansh/OpenPeach/go/internal/sessionstats"
)

type statusData struct {
	Connected bool `json:"connected"`
	Today     struct {
		Interventions int `json:"interventions"`
		TokensSaved   int `json:"tokensSaved"`
	} `json:"today"`
}

func isProjectConnected(cwd string) bool {
	settingsPath := filepath.Join(cwd, ".claude", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return false
	}

	var settings settingsFile
	if err := json.Unmarshal(data, &settings); err != nil {
		return false
	}

	if settings.Hooks == nil {
		return false
	}

	for _, entry := range settings.Hooks.PostToolUse {
		if entry.Matcher != openpeachMatcher {
			continue
		}
		for _, hook := range entry.Hooks {
			if hook.Type == "command" && hook.Command == openpeachCommand {
				return true
			}
		}
	}
	return false
}

func getStatusData(cwd string) statusData {
	connected := isProjectConnected(cwd)
	report := sessionstats.AggregateSessionStats(time.Now())

	return statusData{
		Connected: connected,
		Today: struct {
			Interventions int `json:"interventions"`
			TokensSaved   int `json:"tokensSaved"`
		}{
			Interventions: report.Today.Interventions,
			TokensSaved:   report.Today.TokensSaved,
		},
	}
}

func getStatusLine(cwd string) string {
	sd := getStatusData(cwd)
	dot := brand.IconDisconnected
	connText := "not connected"
	if sd.Connected {
		dot = brand.IconConnected
		connText = "connected"
	}
	return fmt.Sprintf("OpenPeach: %s %s %s today: %d interventions %s %d tokens saved",
		dot, connText, brand.IconBullet,
		sd.Today.Interventions,
		brand.IconBullet,
		sd.Today.TokensSaved,
	)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show connection and today's savings in one line",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, _ := os.Getwd()

		if flagJSON {
			out, _ := json.MarshalIndent(getStatusData(cwd), "", "  ")
			fmt.Println(string(out))
			return nil
		}

		fmt.Println(brand.BoldText(getStatusLine(cwd), brand.Accent))
		return nil
	},
}