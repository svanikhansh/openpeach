package main

// Wordmark header — the ASCII-art block font is gone. The OpenPeach identity
// is a bold gradient wordmark with a muted tagline, rendered with Lip Gloss.
const (
	// Wordmark is the brand line rendered bold through the peach gradient.
	Wordmark = "OpenPeach"
	// Tagline is the muted one-liner under the wordmark.
	Tagline = "Token-aware Claude Code hooks"
)

const (
	RevealSteps      = 10
	RevealIntervalMs = 40
	RevealTotalMs    = RevealSteps * RevealIntervalMs
)

// revealProgress converts a reveal step (0..RevealSteps) into a 0..1 sweep.
func revealProgress(step int) float64 {
	if step >= RevealSteps {
		return 1
	}
	return float64(step) / float64(RevealSteps)
}

// revealedText slices text to the current sweep width so the startup reveal
// reads left-to-right across the wordmark.
func revealedText(text string, step int) string {
	progress := revealProgress(step)
	return text[:int(float64(len(text))*progress)]
}

// renderBanner builds the wordmark block with the reveal sweep applied. The
// wordmark itself is colored through p.wordmark (bold peach gradient); the
// tagline renders muted beneath it.
func renderBanner(p Palette, step int) string {
	label := p.wordmark(revealedText(Wordmark, step))
	return label + "\n" + p.muted(Tagline)
}
