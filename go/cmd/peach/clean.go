package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/svanikhansh/OpenPeach/go/internal/brand"
)

type cleanCandidate struct {
	FilePath   string
	FileName   string
	ModifiedAt int64
}

func findCleanCandidates(days int, now time.Time, logDir string) ([]cleanCandidate, error) {
	if days < 0 {
		return nil, fmt.Errorf("days must be non-negative")
	}

	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()

	entries, err := os.ReadDir(logDir)
	if err != nil {
		return nil, nil // no directory = no candidates
	}

	var candidates []cleanCandidate
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}

		filePath := filepath.Join(logDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().UnixMilli() < cutoff {
			candidates = append(candidates, cleanCandidate{
				FilePath:   filePath,
				FileName:   entry.Name(),
				ModifiedAt: info.ModTime().UnixMilli(),
			})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].ModifiedAt < candidates[j].ModifiedAt
	})

	return candidates, nil
}

var cleanCmd = &cobra.Command{
	Use:   "clean --older-than <days>",
	Short: "Delete old session logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		daysStr, _ := cmd.Flags().GetString("older-than")
		yes, _ := cmd.Flags().GetBool("yes")

		var days int
		_, err := fmt.Sscanf(daysStr, "%d", &days)
		if err != nil || days < 0 {
			fmt.Println(brand.FormatError("Invalid --older-than value.", "Provide a non-negative number of days, e.g. --older-than 30."))
			return nil
		}

		logDir := getSessionLogDir()
		now := time.Now()

		candidates, _ := findCleanCandidates(days, now, logDir)

		if len(candidates) == 0 {
			fmt.Println(brand.MutedText(fmt.Sprintf("No session logs older than %d days.", days)))
			return nil
		}

		fmt.Println(brand.MutedText(fmt.Sprintf("Session logs older than %d days:", days)))
		for _, c := range candidates {
			fmt.Println(brand.ArrowText(fmt.Sprintf("%s (last modified %s)",
				c.FileName,
				time.UnixMilli(c.ModifiedAt).UTC().Format(time.RFC3339),
			)))
		}

		if !yes {
			fmt.Println(brand.MutedText("Dry run only. Re-run with --yes to delete these files."))
			return nil
		}

		deleted := 0
		for _, c := range candidates {
			if err := os.Remove(c.FilePath); err != nil {
				fmt.Println(brand.FormatError(
					fmt.Sprintf("Unable to delete %s.", c.FileName),
					"Check the file permissions and try again.",
				))
			} else {
				deleted++
			}
		}

		s := ""
		if deleted != 1 {
			s = "s"
		}
		fmt.Println(brand.BoldSuccess(fmt.Sprintf("Deleted %d session log%s.", deleted, s)))
		return nil
	},
}

func init() {
	cleanCmd.Flags().String("older-than", "", "Age threshold in days (required)")
	cleanCmd.Flags().Bool("yes", false, "Delete candidates without asking for confirmation")
	cleanCmd.MarkFlagRequired("older-than")
}

// getSessionLogDir is a thin wrapper that's also used by clean/sessions.
func getSessionLogDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".openpeach", "sessions")
	}
	return filepath.Join(home, ".openpeach", "sessions")
}