package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestNamedPrimitiveSMD(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "service.go", `package service
		type Category string
		type Count uint32
		type Filter struct{ Category Category }
		func Get(category Category, counts []*Count, filter Filter) Category { return category }
	`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pi := &PackageInfo{
		PackageName:                          "service",
		Scopes:                               make(map[string][]*ast.Scope),
		Structs:                              make(map[string]*Struct),
		PackageNamesAndAliasesUsedInServices: make(map[string]struct{}),
	}
	pi.collectScopes(file)
	fn := file.Decls[3].(*ast.FuncDecl)
	m := new(Method)
	if err := m.parseArguments(pi, fn, nil); err != nil {
		t.Fatal(err)
	}
	if err := m.parseReturns(pi, fn, nil); err != nil {
		t.Fatal(err)
	}
	pi.parseStructs()
	for i, want := range []SMDType{
		{Type: "String"},
		{Type: "Array", ItemsType: "Integer"},
		{Type: "Object", Ref: "Filter"},
	} {
		if got := m.Args[i].SMDType; got != want {
			t.Errorf("argument %d: got %+v, want %+v", i, got, want)
		}
	}
	if got := m.SMDReturn.SMDType; got != (SMDType{Type: "String"}) {
		t.Errorf("return: got %+v", got)
	}
	if got := pi.Structs["Filter"].Properties[0].SMDType; got != (SMDType{Type: "String"}) {
		t.Errorf("field: got %+v", got)
	}
}
