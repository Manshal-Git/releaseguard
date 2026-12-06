package policy

import "github.com/Manshal-Git/releaseguard/internal/manifest"

type Verdict string

const (
	Allow  Verdict = "Allow"
	Warn   Verdict = "Allow with warning"
	Block  Verdict = "Block"
	Review Verdict = "Manual review required"
)

func EvaluatePermissions(comparison manifest.Comparison, strict bool) Verdict {
	switch {
	case len(comparison.Issues) > 0:
		return Review
	case len(comparison.Added) == 0:
		return Allow
	case strict:
		return Block
	default:
		return Warn
	}
}

func (verdict Verdict) ExitCode() int {
	switch verdict {
	case Block:
		return 1
	case Review:
		return 3
	default:
		return 0
	}
}
