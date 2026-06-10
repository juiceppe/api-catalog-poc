package spec

import (
	"fmt"
	"regexp"

	"github.com/goose-org/catalog-lib/catalog"
)

var (
	protoSyntax  = regexp.MustCompile(`syntax\s*=\s*"(proto\d+)"`)
	protoPackage = regexp.MustCompile(`(?m)^\s*package\s+([^;\s]+)\s*;`)
	protoRPC     = regexp.MustCompile(`(?m)^\s*rpc\s+\w+`)
)

func parseProto(content string) (*ParsedSpec, error) {
	syntax := protoSyntax.FindStringSubmatch(content)
	if len(syntax) < 2 {
		return nil, fmt.Errorf("%w: doesn't look like a .proto file — no `syntax = \"proto...\"` declaration found", ErrParse)
	}
	title := "Protobuf Schema"
	if m := protoPackage.FindStringSubmatch(content); len(m) >= 2 {
		title = m[1]
	}
	rpcs := len(protoRPC.FindAllString(content, -1))
	return &ParsedSpec{
		Language:      LangGRPC,
		APIType:       catalog.APITypeGRPC,
		FileFormat:    FormatProto,
		Title:         title,
		Version:       syntax[1],
		EndpointCount: rpcs,
		EndpointLabel: "RPCs",
		Raw:           content,
	}, nil
}
