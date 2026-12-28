package parser

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestGeneratedJSONImports(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "service.go", `package service
import (
	"encoding/json"
	stdjson "encoding/json"
	"time"
)`, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	pi := PackageInfo{
		Imports:                              f.Imports,
		PackageNamesAndAliasesUsedInServices: map[string]struct{}{"json": {}, "stdjson": {}, "time": {}},
	}
	pi.collectImportsForGeneratedCode()
	got := pi.ImportsIncludedToGeneratedCode
	if len(got) != 2 || got[0] != f.Imports[1] || got[1] != f.Imports[2] {
		t.Fatalf("expected only stdjson and time in additional imports, got %d imports", len(got))
	}
}
