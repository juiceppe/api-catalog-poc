package spec

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/goose-org/catalog-lib/catalog"
	"gopkg.in/yaml.v3"
)

func parseYAML(content string) (*ParsedSpec, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("%w: could not parse as YAML: %s", ErrParse, err.Error())
	}
	return extractStructured(doc, content, FormatYAML)
}

func parseJSON(content string) (*ParsedSpec, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("%w: could not parse as JSON: %s", ErrParse, err.Error())
	}
	return extractStructured(doc, content, FormatJSON)
}

func extractStructured(doc map[string]any, raw string, format FileFormat) (*ParsedSpec, error) {
	if doc == nil {
		return nil, fmt.Errorf("%w: file did not parse to an object", ErrParse)
	}
	if v, ok := stringField(doc, "openapi"); ok && v != "" {
		return extractOpenAPI(doc, raw, format)
	}
	if v, ok := doc["swagger"]; ok {
		if s, isStr := v.(string); isStr && s == "2.0" {
			return extractOpenAPI(doc, raw, format)
		}
		if n, isNum := v.(float64); isNum && n == 2.0 {
			return extractOpenAPI(doc, raw, format)
		}
	}
	if v, ok := stringField(doc, "asyncapi"); ok && v != "" {
		return extractAsyncAPI(doc, raw, format)
	}
	return nil, fmt.Errorf("%w: parsed file but no `openapi:`, `swagger: \"2.0\"`, or `asyncapi:` field. Supported structured formats: OpenAPI 3.x, Swagger 2.0, AsyncAPI 2.x/3.x", ErrParse)
}

type infoBlock struct {
	Title       string
	Version     string
	Description string
}

func extractInfo(doc map[string]any) (infoBlock, error) {
	info, ok := doc["info"].(map[string]any)
	if !ok {
		return infoBlock{}, fmt.Errorf("%w: missing `info` block", ErrParse)
	}
	title, _ := stringField(info, "title")
	title = strings.TrimSpace(title)
	if title == "" {
		return infoBlock{}, fmt.Errorf("%w: missing or empty `info.title`", ErrParse)
	}
	version, _ := stringField(info, "version")
	version = strings.TrimSpace(version)
	if version == "" {
		version = "unknown"
	}
	description, _ := stringField(info, "description")
	return infoBlock{Title: title, Version: version, Description: strings.TrimSpace(description)}, nil
}

func extractOpenAPI(doc map[string]any, raw string, format FileFormat) (*ParsedSpec, error) {
	info, err := extractInfo(doc)
	if err != nil {
		return nil, err
	}
	paths, _ := doc["paths"].(map[string]any)
	return &ParsedSpec{
		Language:      LangOpenAPI,
		APIType:       catalog.APITypeOpenAPI,
		FileFormat:    format,
		Title:         info.Title,
		Version:       info.Version,
		Description:   info.Description,
		EndpointCount: len(paths),
		EndpointLabel: "Paths",
		Raw:           raw,
	}, nil
}

func extractAsyncAPI(doc map[string]any, raw string, format FileFormat) (*ParsedSpec, error) {
	info, err := extractInfo(doc)
	if err != nil {
		return nil, err
	}
	channels, _ := doc["channels"].(map[string]any)
	return &ParsedSpec{
		Language:      LangAsyncAPI,
		APIType:       catalog.APITypeAsyncAPI,
		FileFormat:    format,
		Title:         info.Title,
		Version:       info.Version,
		Description:   info.Description,
		EndpointCount: len(channels),
		EndpointLabel: "Channels",
		Raw:           raw,
	}, nil
}

func stringField(m map[string]any, k string) (string, bool) {
	v, ok := m[k]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}
