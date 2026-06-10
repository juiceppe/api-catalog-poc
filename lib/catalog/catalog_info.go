package catalog

import (
	"regexp"
	"strings"
)

var unsafeYAMLScalar = regexp.MustCompile(`[:#\n'"]`)

func yamlScalar(value string) string {
	if value == "" {
		return `""`
	}
	if unsafeYAMLScalar.MatchString(value) ||
		strings.HasPrefix(value, " ") ||
		strings.HasPrefix(value, "\t") ||
		strings.HasSuffix(value, " ") ||
		strings.HasSuffix(value, "\t") {
		escaped := strings.ReplaceAll(value, "'", "''")
		return "'" + escaped + "'"
	}
	return value
}

// BuildCatalogInfoYAML emits a Backstage-compatible catalog-info.yaml for the
// given API. The output is byte-identical to
// frontend/lib/catalogInfo.ts::buildCatalogInfoYaml for the same input.
//
// `environment` is added as a custom spec.environment field — Backstage's
// schema allows additional spec keys, so the artifact stays paste-compatible
// with a real Backstage instance.
func BuildCatalogInfoYAML(api API) string {
	var b strings.Builder
	b.WriteString("apiVersion: backstage.io/v1alpha1\n")
	b.WriteString("kind: API\n")
	b.WriteString("metadata:\n")
	b.WriteString("  name: " + api.Name + "\n")
	b.WriteString("  description: " + yamlScalar(api.Description) + "\n")
	b.WriteString("  tags:\n")
	b.WriteString("    - " + yamlScalar(string(api.DataType)) + "\n")
	b.WriteString("spec:\n")
	b.WriteString("  type: " + string(api.Type) + "\n")
	b.WriteString("  lifecycle: " + string(api.Lifecycle) + "\n")
	b.WriteString("  environment: " + string(api.Environment) + "\n")
	b.WriteString("  owner: " + yamlScalar(api.Owner) + "\n")
	b.WriteString(`  definition: ""    # populated by the Go CLI on first crawl` + "\n")
	return b.String()
}
