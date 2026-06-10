// Package scoring computes a readiness/quality score for a catalogue entry
// against a fixed rule set. Scoring is pure: given an API plus the current
// time, every call produces the same Report.
package scoring

import "github.com/goose-org/catalog-lib/catalog"

// Rule is one check that contributes to the readiness score.
type Rule struct {
	ID          string
	Description string
	Weight      int
	Check       func(catalog.API) (passed bool, message string)
}

// RuleResult is one rule's outcome, self-contained for JSON / table output.
type RuleResult struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Weight      int    `json:"weight"`
	Passed      bool   `json:"passed"`
	Message     string `json:"message,omitempty"`
}

// Report is the full scoring outcome for one API.
type Report struct {
	APIID    string       `json:"apiId"`
	Score    int          `json:"score"`
	MaxScore int          `json:"maxScore"`
	Results  []RuleResult `json:"results"`
}
