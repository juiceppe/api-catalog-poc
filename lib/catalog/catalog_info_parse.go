package catalog

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

type catalogInfoDoc struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name        string   `yaml:"name"`
		Description string   `yaml:"description"`
		Tags        []string `yaml:"tags"`
	} `yaml:"metadata"`
	Spec struct {
		Type        string `yaml:"type"`
		Lifecycle   string `yaml:"lifecycle"`
		Environment string `yaml:"environment"`
		Owner       string `yaml:"owner"`
		Definition  string `yaml:"definition"`
	} `yaml:"spec"`
}

// ParseCatalogInfoYAML decodes a Backstage catalog-info.yaml into a partial
// API record. Used by `goose crawl` to score discovered files. Unknown
// metadata keys (e.g. annotations) are silently ignored.
//
// If lifecycle/environment/type are not one of the four known enum values,
// the field is left zero — scoring rules report this as "missing".
// CreatedAt defaults to "now" because crawled files have no inherent
// creation timestamp; the freshness rule will pass on freshly-crawled
// catalogues, which is the honest signal.
func ParseCatalogInfoYAML(raw []byte) (*API, error) {
	var doc catalogInfoDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("yaml: %w", err)
	}
	if doc.APIVersion != "backstage.io/v1alpha1" {
		return nil, fmt.Errorf("unsupported apiVersion %q (want backstage.io/v1alpha1)", doc.APIVersion)
	}
	if doc.Kind != "API" {
		return nil, fmt.Errorf("unsupported kind %q (want API)", doc.Kind)
	}
	if doc.Metadata.Name == "" {
		return nil, fmt.Errorf("metadata.name is required")
	}

	var dataType DataType
	if len(doc.Metadata.Tags) > 0 {
		candidate := DataType(doc.Metadata.Tags[0])
		if IsValidDataType(candidate) {
			dataType = candidate
		}
	}

	apiType := APIType(doc.Spec.Type)
	if !IsValidAPIType(apiType) {
		apiType = ""
	}
	lifecycle := Lifecycle(doc.Spec.Lifecycle)
	if !IsValidLifecycle(lifecycle) {
		lifecycle = ""
	}
	env := Environment(doc.Spec.Environment)
	if !IsValidEnvironment(env) {
		env = ""
	}

	api := &API{
		Name:        doc.Metadata.Name,
		Type:        apiType,
		Owner:       doc.Spec.Owner,
		DataType:    dataType,
		Environment: env,
		Description: doc.Metadata.Description,
		Lifecycle:   lifecycle,
		Source:      SourceLegacyUpload,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	if env != "" {
		api.ID = BuildAPIID(api.Name, api.Owner, env)
	}
	return api, nil
}
