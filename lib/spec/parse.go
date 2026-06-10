// Package spec parses an uploaded API specification file and extracts
// catalogue-relevant metadata (title, version, endpoint count, etc.) without
// pulling a full spec library. It is a Go port of frontend/lib/parseSpec.ts.
package spec

import (
	"errors"
	"regexp"
	"strings"

	"github.com/goose-org/catalog-lib/catalog"
)

// Language identifies the kind of specification document.
type Language string

const (
	LangOpenAPI  Language = "openapi"
	LangAsyncAPI Language = "asyncapi"
	LangGraphQL  Language = "graphql"
	LangGRPC     Language = "grpc"
)

// FileFormat identifies the on-disk encoding.
type FileFormat string

const (
	FormatYAML    FileFormat = "yaml"
	FormatJSON    FileFormat = "json"
	FormatGraphQL FileFormat = "graphql"
	FormatProto   FileFormat = "proto"
)

// ParsedSpec is the result of a successful parse.
type ParsedSpec struct {
	Language      Language        `json:"language"`
	APIType       catalog.APIType `json:"apiType"`
	FileFormat    FileFormat      `json:"fileFormat"`
	Title         string          `json:"title"`
	Version       string          `json:"version"`
	Description   string          `json:"description,omitempty"`
	EndpointCount int             `json:"endpointCount"`
	EndpointLabel string          `json:"endpointLabel"`
	Raw           string          `json:"raw"`
}

// ErrParse is returned for any malformed or unrecognised input. Callers may
// match with errors.Is for a flat "couldn't parse" signal.
var ErrParse = errors.New("spec parse error")

// ParseSpec dispatches by file extension first, then content sniffing. Mirrors
// frontend/lib/parseSpec.ts::parseSpec.
func ParseSpec(content, filename string) (*ParsedSpec, error) {
	ext := lowerExt(filename)
	trimmed := strings.TrimSpace(content)

	switch ext {
	case "proto":
		return parseProto(content)
	case "graphql", "graphqls", "gql":
		return parseGraphQL(content)
	case "json":
		return parseJSON(content)
	case "yaml", "yml":
		return parseYAML(content)
	}

	// No / unknown extension — content sniff.
	if strings.HasPrefix(trimmed, "{") {
		return parseJSON(content)
	}
	if regexp.MustCompile(`(?m)^\s*syntax\s*=\s*"proto\d+"`).MatchString(trimmed) {
		return parseProto(content)
	}
	if regexp.MustCompile(`\btype\s+\w+\s*[{(]`).MatchString(trimmed) ||
		regexp.MustCompile(`\bschema\s*\{`).MatchString(trimmed) {
		return parseGraphQL(content)
	}
	return parseYAML(content)
}

func lowerExt(filename string) string {
	lower := strings.ToLower(filename)
	if i := strings.LastIndex(lower, "."); i >= 0 {
		return lower[i+1:]
	}
	return ""
}
