package scoring

import (
	"strings"
	"time"

	"github.com/goose-org/catalog-lib/catalog"
)

// DefaultRules is the canonical rule set. Total weight = 15.
//
// The set covers the four signals the user asked about in plain language:
//   - "does the API have an owner"     → has-owner
//   - "is it described / classified"   → has-description, environment-set, lifecycle-set
//   - "is it up to date / maintained"  → lifecycle-not-deprecated, freshness-180d
//   - "has a real spec attached"       → has-spec, spec-has-title, spec-has-version, spec-has-endpoints
var DefaultRules = []Rule{
	{
		ID: "has-owner", Description: "API has an owner team", Weight: 2,
		Check: func(a catalog.API) (bool, string) {
			if strings.TrimSpace(a.Owner) == "" {
				return false, "owner is empty"
			}
			return true, ""
		},
	},
	{
		ID: "has-description", Description: "API has a description", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			if strings.TrimSpace(a.Description) == "" {
				return false, "description is empty"
			}
			return true, ""
		},
	},
	{
		ID: "lifecycle-set", Description: "Lifecycle is declared", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			if !catalog.IsValidLifecycle(a.Lifecycle) {
				return false, "lifecycle is missing or not a known value"
			}
			return true, ""
		},
	},
	{
		ID: "environment-set", Description: "Environment is declared", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			if !catalog.IsValidEnvironment(a.Environment) {
				return false, "environment is missing or not a known value"
			}
			return true, ""
		},
	},
	{
		ID: "lifecycle-not-deprecated", Description: "API is still maintained (not deprecated)", Weight: 2,
		Check: func(a catalog.API) (bool, string) {
			if a.Lifecycle == catalog.LifecycleDeprecated {
				return false, "lifecycle is deprecated"
			}
			return true, ""
		},
	},
	{
		ID: "has-spec", Description: "API has a specification attached", Weight: 3,
		Check: func(a catalog.API) (bool, string) {
			if a.Spec == nil || a.Spec.Raw == "" {
				return false, "no spec uploaded"
			}
			return true, ""
		},
	},
	{
		ID: "spec-has-title", Description: "Spec declares a title", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			if a.Spec == nil || a.Spec.Title == "" {
				return false, "spec missing or has no title"
			}
			return true, ""
		},
	},
	{
		ID: "spec-has-version", Description: "Spec declares a real version", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			if a.Spec == nil || a.Spec.Version == "" || a.Spec.Version == "unknown" {
				return false, "spec missing or has no version"
			}
			return true, ""
		},
	},
	{
		ID: "spec-has-endpoints", Description: "Spec declares at least one endpoint", Weight: 2,
		Check: func(a catalog.API) (bool, string) {
			if a.Spec == nil || a.Spec.EndpointCount < 1 {
				return false, "no endpoints (paths / channels / types / rpcs)"
			}
			return true, ""
		},
	},
	{
		ID: "freshness-180d", Description: "Registered within the last 180 days", Weight: 1,
		Check: func(a catalog.API) (bool, string) {
			t, err := time.Parse(time.RFC3339, a.CreatedAt)
			if err != nil {
				return false, "createdAt unparseable"
			}
			if time.Since(t) > 180*24*time.Hour {
				return false, "older than 180 days"
			}
			return true, ""
		},
	},
}
