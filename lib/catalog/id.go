package catalog

import (
	"encoding/base64"
	"strings"
)

// BuildAPIID derives the canonical identifier for an API record. It must
// produce the exact same bytes as frontend/lib/createApi.ts::buildApiId so the
// frontend and Go side agree on identity.
//
// The owner is trimmed before encoding (matching the JS .trim() call); the
// frontend trims at form-submit time, so any persisted owner is already
// trimmed but we re-apply it defensively in case callers pass raw input.
func BuildAPIID(name, owner string, env Environment) string {
	composite := name + ":" + strings.TrimSpace(owner) + ":" + string(env)
	return base64.RawURLEncoding.EncodeToString([]byte(composite))
}
