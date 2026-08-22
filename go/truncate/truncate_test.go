package truncate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// payload mirrors the PostToolUse payload JSON structure.
type payload struct {
	SessionID    string          `json:"session_id"`
	ToolName     string          `json:"tool_name"`
	ToolInput    map[string]any  `json:"tool_input"`
	ToolResponse *toolResponse   `json:"tool_response"`
	CWD          string          `json:"cwd"`
}

type toolResponse struct {
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
	Output string `json:"output,omitempty"`
}

func (tr *toolResponse) getOutput() string {
	if tr.Output != "" {
		return tr.Output
	}
	if tr.Stdout != "" {
		return tr.Stdout
	}
	return tr.Stderr
}

type fixture struct {
	name            string
	filename        string
	payload         payload
	importantLines  []string
	shouldTruncate  bool
}

func loadFixtures(t *testing.T) []fixture {
	t.Helper()

	testdataDir := filepath.Join("testdata")
	entries, err := os.ReadDir(testdataDir)
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	var fixtures []fixture
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(testdataDir, entry.Name()))
		if err != nil {
			t.Fatalf("failed to read %s: %v", entry.Name(), err)
		}

		var pl payload
		if err := json.Unmarshal(data, &pl); err != nil {
			t.Fatalf("failed to parse %s: %v", entry.Name(), err)
		}

		output := ""
		if pl.ToolResponse != nil {
			output = pl.ToolResponse.getOutput()
		}

		f := fixture{
			name:     strings.TrimSuffix(entry.Name(), ".json"),
			filename: entry.Name(),
			payload:  pl,
		}
		f.shouldTruncate = len(output) > Threshold

		// Per-fixture important lines — these are the corrected per-fixture
		// assertions from the TypeScript validation harness, NOT a shared list.
		switch {
		case strings.Contains(entry.Name(), "test-suite-failure"):
			f.importantLines = []string{
				"FAIL  tests/integration/api.test.ts",
				"Expected: 201",
				"Received: 500",
				"Test Suites: 1 failed, 16 passed, 17 total",
			}
		case strings.Contains(entry.Name(), "pytest-output"):
			f.importantLines = []string{
				"test_checkout_flow",
				"AssertionError: assert False == True",
			}
		case strings.Contains(entry.Name(), "git-diff-large"):
			f.importantLines = []string{
				"src/components/ImportantChange.tsx",
				"const [loading, setLoading] = true",
			}
		case strings.Contains(entry.Name(), "grep-result"):
			f.importantLines = []string{
				"src/components/ImportantChange.tsx:15:  // REAL BUG: Missing await causes silent data loss in production",
			}
		case strings.Contains(entry.Name(), "many-errors"):
			f.importantLines = []string{
				"ERROR: Connection timeout",
				"FAIL: test_user_login",
				"Exception: NullPointerException",
				"AssertionError: expected true got false",
				"Traceback (most recent call last)",
				"FAIL: test_payment_process",
				"ERROR: Database connection failed",
				"assert response.status == 200",
				"Expected: 200",
				"Received: 500",
				"FAIL: test_inventory_check",
				"Exception: OutOfMemoryError",
				"FAIL: test_email_send",
				"AssertionError: assert user != null",
			}
		case strings.Contains(entry.Name(), "scattered-errors"):
			f.importantLines = []string{
				"ERROR: scattered failure 01",
				"ERROR: scattered failure 12",
			}
		}
		// json-dump, short-output, build-output: importantLines stays nil

		fixtures = append(fixtures, f)
	}

	sort.Slice(fixtures, func(i, j int) bool {
		return fixtures[i].name < fixtures[j].name
	})
	return fixtures
}

func TestAllFixtures(t *testing.T) {
	fixtures := loadFixtures(t)
	t.Logf("Loaded %d fixtures", len(fixtures))

	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			output := ""
			if f.payload.ToolResponse != nil {
				output = f.payload.ToolResponse.getOutput()
			}

			result := TruncateOutput(output)
			wasTruncated := result.WasTruncated()

			t.Logf("  Original: %d chars, %d lines", result.OriginalChars, len(strings.Split(output, "\n")))
			t.Logf("  Truncated: %d chars (%s)", result.TruncatedChars, map[bool]string{true: "YES", false: "NO"}[wasTruncated])

			// Check truncation trigger
			if f.shouldTruncate && !wasTruncated {
				t.Errorf("Expected truncation but output was not truncated")
			} else if !f.shouldTruncate && wasTruncated {
				t.Errorf("Unexpected truncation on short output")
			} else if f.shouldTruncate && wasTruncated {
				t.Logf("  ✓ Truncation triggered as expected")
				t.Logf("  Tokens saved estimate: ~%d", result.TokensSaved())
			} else {
				t.Logf("  ✓ No truncation needed (under threshold)")
			}

			// Special check for scattered-errors anchor cap marker
			if f.name == "scattered-errors" {
				if !strings.Contains(result.Truncated, "[...+") {
					t.Errorf("Expected the anchor cap marker for scattered errors")
				} else {
					t.Logf("  ✓ Anchor cap marker emitted for scattered errors")
				}
			}

			// Check important lines are preserved
			for _, importantLine := range f.importantLines {
				inOriginal := strings.Contains(output, importantLine)
				inTruncated := strings.Contains(result.Truncated, importantLine)

				if inOriginal && !inTruncated {
					t.Errorf("Important line LOST after truncation: %q", importantLine)
				} else if inOriginal && inTruncated {
					display := importantLine
					if len(display) > 80 {
						display = display[:80] + "..."
					}
					t.Logf("  ✓ Important line PRESERVED: %q", display)
				} else if !inOriginal {
					display := importantLine
					if len(display) > 80 {
						display = display[:80] + "..."
					}
					t.Logf("  ⚠ Important line not found in original: %q", display)
				}
			}
		})
	}
}

// Verify all truncations produce output strictly smaller than the input
// when the input exceeds the threshold.
func TestTruncationAlwaysReducesSize(t *testing.T) {
	fixtures := loadFixtures(t)

	for _, f := range fixtures {
		output := ""
		if f.payload.ToolResponse != nil {
			output = f.payload.ToolResponse.getOutput()
		}

		if len(output) <= Threshold {
			continue // not expected to truncate
		}

		result := TruncateOutput(output)
		if result.TruncatedChars >= result.OriginalChars {
			t.Errorf("%s: truncated (%d) >= original (%d) — truncation must always reduce size",
				f.name, result.TruncatedChars, result.OriginalChars)
		}
	}
}

// Verify that hardCharTruncate is always smaller for large inputs.
func TestHardCharTruncateReducesSize(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
	}{
		{"single-huge-line", strings.Repeat("x", 10000)},
		{"newline-only", strings.Repeat("\n", 3000)},
		{"budget-overlap", strings.Repeat("abcdefghij", 300) + "\n" + strings.Repeat("k", 2000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := hardCharTruncate(tc.input)
			if result.TruncatedChars >= result.OriginalChars {
				t.Errorf("hardCharTruncate: truncated (%d) >= original (%d)",
					result.TruncatedChars, result.OriginalChars)
			}
		})
	}
}