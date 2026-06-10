package scoring

import "github.com/goose-org/catalog-lib/catalog"

// Score evaluates an API against DefaultRules and returns a Report whose
// Score is 100 * passedWeight / totalWeight, rounded to the nearest integer.
func Score(api catalog.API) Report {
	return ScoreWith(api, DefaultRules)
}

// ScoreWith evaluates an API against an explicit rule set. Useful for tests
// and for the upcoming MCP slice that may want to expose a subset of rules.
func ScoreWith(api catalog.API, rules []Rule) Report {
	results := make([]RuleResult, 0, len(rules))
	passed, total := 0, 0
	for _, r := range rules {
		ok, msg := r.Check(api)
		results = append(results, RuleResult{
			ID:          r.ID,
			Description: r.Description,
			Weight:      r.Weight,
			Passed:      ok,
			Message:     msg,
		})
		total += r.Weight
		if ok {
			passed += r.Weight
		}
	}
	score := 0
	if total > 0 {
		score = int((float64(passed)*100/float64(total) + 0.5))
	}
	return Report{
		APIID:    api.ID,
		Score:    score,
		MaxScore: 100,
		Results:  results,
	}
}
