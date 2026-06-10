package spec

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/goose-org/catalog-lib/catalog"
)

var (
	gqlDefinition = regexp.MustCompile(`\b(type|interface|enum|input|union|scalar|schema|directive)\s+\w+`)
	gqlTypeOnly   = regexp.MustCompile(`\btype\s+\w+`)
	gqlComment    = regexp.MustCompile(`(?m)^\s*#\s*(.+)$`)
)

func parseGraphQL(content string) (*ParsedSpec, error) {
	if !gqlDefinition.MatchString(content) {
		return nil, fmt.Errorf("%w: doesn't look like a GraphQL SDL — no `type`, `interface`, `enum`, `input`, `union`, `scalar`, `schema`, or `directive` definitions found", ErrParse)
	}
	title := "GraphQL Schema"
	if m := gqlComment.FindStringSubmatch(content); len(m) >= 2 {
		title = strings.TrimSpace(m[1])
	}
	endpoints := len(gqlTypeOnly.FindAllString(content, -1))
	return &ParsedSpec{
		Language:      LangGraphQL,
		APIType:       catalog.APITypeGraphQL,
		FileFormat:    FormatGraphQL,
		Title:         title,
		Version:       "sdl",
		EndpointCount: endpoints,
		EndpointLabel: "Types",
		Raw:           content,
	}, nil
}
