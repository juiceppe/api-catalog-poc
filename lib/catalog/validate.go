package catalog

import (
	"regexp"
	"strings"
)

// NameRegex matches the kebab-case rule used by the frontend:
// lowercase letters/digits/hyphens, must start with a letter, must end with a
// letter or digit, at least two characters total.
var NameRegex = regexp.MustCompile(`^[a-z][a-z0-9-]*[a-z0-9]$`)

// CreateAPIInput is the body of POST /apis and the parameters to
// goose api create. It mirrors frontend/lib/createApi.ts::CreateAPIInput.
// When Spec is provided, the API is recorded with Source = legacy-upload;
// otherwise the API is treated as self-service.
type CreateAPIInput struct {
	Name        string      `json:"name"`
	Type        APIType     `json:"type"`
	Owner       string      `json:"owner"`
	DataType    DataType    `json:"dataType"`
	Environment Environment `json:"environment"`
	Description string      `json:"description"`
	Lifecycle   Lifecycle   `json:"lifecycle"`
	Spec        *APISpec    `json:"spec,omitempty"`
}

// UpdateAPIInput is the body of PUT /apis/{id}. All fields are optional and
// only set fields override the existing record. ID, Name, Owner, Environment
// are immutable (changing any would change the ID, which would be a delete+
// create instead).
type UpdateAPIInput struct {
	DataType    *DataType  `json:"dataType,omitempty"`
	Description *string    `json:"description,omitempty"`
	Lifecycle   *Lifecycle `json:"lifecycle,omitempty"`
	Type        *APIType   `json:"type,omitempty"`
	Quality     *int       `json:"quality,omitempty"`
	Spec        *APISpec   `json:"spec,omitempty"`
}

// ValidationErrors maps a CreateAPIInput field name to a user-facing message.
type ValidationErrors map[string]string

// Validate mirrors frontend/lib/createApi.ts::validate. Empty map ⇒ valid.
func Validate(in CreateAPIInput) ValidationErrors {
	errs := ValidationErrors{}
	switch {
	case in.Name == "":
		errs["name"] = "Required"
	case !NameRegex.MatchString(in.Name):
		errs["name"] = "Use kebab-case: lowercase letters, digits, hyphens (no leading/trailing dash, min 2 chars)."
	}
	if strings.TrimSpace(in.Owner) == "" {
		errs["owner"] = "Required"
	}
	if !IsValidAPIType(in.Type) {
		errs["type"] = "Required"
	}
	if !IsValidDataType(in.DataType) {
		errs["dataType"] = "Required"
	}
	if !IsValidEnvironment(in.Environment) {
		errs["environment"] = "Required"
	}
	if strings.TrimSpace(in.Description) == "" {
		errs["description"] = "Required"
	}
	if !IsValidLifecycle(in.Lifecycle) {
		errs["lifecycle"] = "Required"
	}
	return errs
}
