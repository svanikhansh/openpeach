// Package truncate implements OpenPeach's content-aware output truncation.
// It preserves lines containing errors, test failures, assertions, and
// git diff changes while trimming the verbose middle sections of tool output.
//
// This is a direct port of src/lib/truncate-output.ts — the thresholds,
// budgets, and anchor patterns are byte-identical to the TypeScript version.
// Character counts use rune count (utf8.RuneCountInString) to match
// JavaScript's .length semantics for all BMP characters.
package truncate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	Threshold         = 2000
	HeadCharBudget    = 1200
	TailCharBudget    = 600
	MaxAnchorBlocks   = 15
	AnchorContextLines = 2
)

// Important lines: errors, failures, assertions, stack traces
var anchorPattern = regexp.MustCompile(`(?i)error|fail|exception|✗|assert|expected:|received:|traceback`)

// Actual code changes in diff output: +/- followed by real content.
// Tolerates one leading space so hunks embedded in other output still match;
// purely-whitespace changes are ignored.
var diffChangePattern = regexp.MustCompile(`^ ?[+-]\s*\S`)

// Diff file headers, likewise tolerant of a leading space
var diffHeaderPattern = regexp.MustCompile(`^ ?(diff --git|--- |\+\+\+ )`)

// chrLen returns the number of characters (runes) in s, matching JavaScript's
// .length for all BMP characters. This is used for all threshold checks and
// budget accounting so the Go port produces identical character counts to the
// TypeScript original.
func chrLen(s string) int {
	return utf8.RuneCountInString(s)
}

// Result holds the output of a truncation operation.
type Result struct {
	Truncated      string
	OriginalChars  int
	TruncatedChars int
}

// WasTruncated reports whether any characters were actually removed.
func (r Result) WasTruncated() bool {
	return r.OriginalChars != r.TruncatedChars
}

// TokensSaved estimates the number of tokens saved by truncation
// (using the same 4:1 approximation as the Node version, with Math.round).
func (r Result) TokensSaved() int {
	saved := r.OriginalChars - r.TruncatedChars
	if saved < 0 {
		return 0
	}
	// Match JS Math.round: add 2 (half of 4) before integer division
	return (saved + 2) / 4
}

type anchorBlock struct {
	startIdx int
	endIdx   int
}

func isAnchorLine(line string, isDiffOutput bool) bool {
	if anchorPattern.MatchString(line) {
		return true
	}
	if isDiffOutput && (diffChangePattern.MatchString(line) || diffHeaderPattern.MatchString(line)) {
		return true
	}
	return false
}

// fitLinesFromStart returns the largest count of lines from the beginning
// whose total char cost (with newlines) fits within budget. Always includes
// at least one line. Char cost uses rune count, matching JS .length.
func fitLinesFromStart(lines []string, budget int) int {
	used := 0
	count := 0
	for i := 0; i < len(lines); i++ {
		cost := chrLen(lines[i]) + 1
		if count > 0 && used+cost > budget {
			break
		}
		used += cost
		count++
	}
	return count
}

// fitLinesFromEnd returns the smallest start index such that the lines from
// there to the end fit the budget. Always includes at least the last line.
// Char cost uses rune count, matching JS .length.
func fitLinesFromEnd(lines []string, budget int) int {
	used := 0
	count := 0
	for i := len(lines) - 1; i >= 0; i-- {
		cost := chrLen(lines[i]) + 1
		if count > 0 && used+cost > budget {
			break
		}
		used += cost
		count++
	}
	return len(lines) - count
}

// sliceByRune returns s truncated to at most n runes from the start, or from
// the end if fromEnd is true. This avoids corrupting multi-byte UTF-8
// sequences when doing budget-based slicing.
func sliceByRune(s string, n int, fromEnd bool) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if n >= len(runes) {
		return s
	}
	if fromEnd {
		return string(runes[len(runes)-n:])
	}
	return string(runes[:n])
}

// hardCharTruncate does raw character slicing for degenerate shapes (one huge
// line, or budgets that would overlap). Always produces output strictly
// smaller than the input when the input exceeds Threshold.
func hardCharTruncate(output string) Result {
	outputChars := chrLen(output)

	head := sliceByRune(output, HeadCharBudget, false)
	tail := sliceByRune(output, TailCharBudget, true)

	omitted := outputChars - HeadCharBudget - TailCharBudget
	if omitted < 0 {
		omitted = 0
	}

	truncated := fmt.Sprintf("%s\n[...%d chars omitted...]\n%s", head, omitted, tail)
	return Result{
		Truncated:      truncated,
		OriginalChars:  outputChars,
		TruncatedChars: chrLen(truncated),
	}
}

// collectAnchorBlocks scans the middle lines for anchor matches. Each matched
// line gets AnchorContextLines of context on each side; overlapping windows
// merge. Stops collecting at MaxAnchorBlocks but keeps counting further
// matches so the caller can report them.
func collectAnchorBlocks(middleLines []string, isDiffOutput bool) (blocks []anchorBlock, additionalMatches int) {
	for i := 0; i < len(middleLines); i++ {
		if !isAnchorLine(middleLines[i], isDiffOutput) {
			continue
		}

		contextStart := i - AnchorContextLines
		if contextStart < 0 {
			contextStart = 0
		}
		contextEnd := i + AnchorContextLines + 1
		if contextEnd > len(middleLines) {
			contextEnd = len(middleLines)
		}

		if len(blocks) > 0 {
			last := &blocks[len(blocks)-1]
			if contextStart <= last.endIdx {
				if contextEnd > last.endIdx {
					last.endIdx = contextEnd
				}
				continue
			}
		}

		if len(blocks) >= MaxAnchorBlocks {
			additionalMatches++
			continue
		}

		blocks = append(blocks, anchorBlock{startIdx: contextStart, endIdx: contextEnd})
	}
	return blocks, additionalMatches
}

// TruncateOutput applies the OpenPeach truncation heuristic to tool output.
// It returns the truncated string along with original and truncated character
// counts.
func TruncateOutput(output string) Result {
	originalChars := chrLen(output)

	// The single gate: only total character length decides whether to truncate
	if originalChars <= Threshold {
		return Result{
			Truncated:      output,
			OriginalChars:  originalChars,
			TruncatedChars: originalChars,
		}
	}

	lines := strings.Split(output, "\n")

	if len(lines) <= 1 {
		return hardCharTruncate(output)
	}

	headEndIdx := fitLinesFromStart(lines, HeadCharBudget)
	tailStartIdx := fitLinesFromEnd(lines, TailCharBudget)

	// Budgets cover the whole output — fall back to raw char slicing so we
	// always shrink past the gate
	if headEndIdx >= tailStartIdx {
		return hardCharTruncate(output)
	}

	headLines := lines[:headEndIdx]
	tailLines := lines[tailStartIdx:]
	middleLines := lines[headEndIdx:tailStartIdx]

	isDiffOutput := false
	for _, line := range lines {
		if diffHeaderPattern.MatchString(line) {
			isDiffOutput = true
			break
		}
	}

	blocks, additionalMatches := collectAnchorBlocks(middleLines, isDiffOutput)

	var result strings.Builder
	result.WriteString(strings.Join(headLines, "\n"))

	consumedUpTo := 0
	for _, block := range blocks {
		omittedBefore := block.startIdx - consumedUpTo
		if omittedBefore > 0 {
			fmt.Fprintf(&result, "\n[...%d lines omitted...]", omittedBefore)
		}
		blockLines := middleLines[block.startIdx:block.endIdx]
		result.WriteString("\n>>> ")
		result.WriteString(strings.Join(blockLines, "\n"))
		consumedUpTo = block.endIdx
	}

	omittedAfter := len(middleLines) - consumedUpTo
	if omittedAfter > 0 {
		fmt.Fprintf(&result, "\n[...%d lines omitted...]", omittedAfter)
	}

	if additionalMatches > 0 {
		fmt.Fprintf(&result, "\n[...+%d additional matches omitted...]", additionalMatches)
	}

	result.WriteString("\n")
	result.WriteString(strings.Join(tailLines, "\n"))

	truncated := result.String()
	return Result{
		Truncated:      truncated,
		OriginalChars:  originalChars,
		TruncatedChars: chrLen(truncated),
	}
}