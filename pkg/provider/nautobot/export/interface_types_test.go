/*
 *
 *  MIT License
 *
 *  (C) Copyright 2026 Hewlett Packard Enterprise Development LP
 *
 *  Permission is hereby granted, free of charge, to any person obtaining a
 *  copy of this software and associated documentation files (the "Software"),
 *  to deal in the Software without restriction, including without limitation
 *  the rights to use, copy, modify, merge, publish, distribute, sublicense,
 *  and/or sell copies of the Software, and to permit persons to whom the
 *  Software is furnished to do so, subject to the following conditions:
 *
 *  The above copyright notice and this permission notice shall be included
 *  in all copies or substantial portions of the Software.
 *
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
 *  THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
 *  OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
 *  ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 *  OTHER DEALINGS IN THE SOFTWARE.
 *
 */
package export

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"testing"
)

// generatedInterfaceTypes parses the pinned Nautobot client and returns the
// string values of every InterfaceTypeValue constant.
func generatedInterfaceTypes(t *testing.T) map[string]struct{} {
	t.Helper()
	source := filepath.Join("..", "..", "..", "nautobot", "nautobot_api.go")
	file, err := parser.ParseFile(token.NewFileSet(), source, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse generated client: %v", err)
	}
	values := make(map[string]struct{})
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		collectInterfaceTypeValues(gen, values)
	}
	return values
}

func collectInterfaceTypeValues(gen *ast.GenDecl, values map[string]struct{}) {
	for _, spec := range gen.Specs {
		if value, ok := interfaceTypeConstValue(spec); ok {
			values[value] = struct{}{}
		}
	}
}

// interfaceTypeConstValue returns the string literal of a `X InterfaceTypeValue = "..."` spec.
func interfaceTypeConstValue(spec ast.Spec) (string, bool) {
	value, ok := spec.(*ast.ValueSpec)
	if !ok || len(value.Values) != 1 {
		return "", false
	}
	if ident, ok := value.Type.(*ast.Ident); !ok || ident.Name != "InterfaceTypeValue" {
		return "", false
	}
	lit, ok := value.Values[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	unquoted, err := strconv.Unquote(lit.Value)
	return unquoted, err == nil
}

func TestNautobotInterfaceTypesMatchGeneratedEnum(t *testing.T) {
	generated := generatedInterfaceTypes(t)
	if len(generated) == 0 {
		t.Fatal("no InterfaceTypeValue constants found in the generated client")
	}
	for value := range generated {
		if !isValidNautobotInterfaceType(value) {
			t.Errorf("generated enum value %q missing from nautobotInterfaceTypes", value)
		}
	}
	for value := range nautobotInterfaceTypes {
		if _, ok := generated[value]; !ok {
			t.Errorf("nautobotInterfaceTypes has %q, which the generated client lacks", value)
		}
	}
}

func TestMapInterfaceTypePassesThroughEveryNautobotValue(t *testing.T) {
	for value := range nautobotInterfaceTypes {
		if got := mapInterfaceType(value); got != value {
			t.Errorf("mapInterfaceType(%q) = %q, want unchanged", value, got)
		}
	}
	if got := mapInterfaceType("10GBASE-X-XFP"); got != "10gbase-x-xfp" {
		t.Errorf("mapInterfaceType(10GBASE-X-XFP) = %q, want 10gbase-x-xfp", got)
	}
}

func TestMapInterfaceTypeAliasesAndUnknown(t *testing.T) {
	if got := mapInterfaceType("1gbase-t"); got != "1000base-t" {
		t.Errorf("alias 1gbase-t = %q, want 1000base-t", got)
	}
	if got := mapInterfaceType(" nvlink "); got != " nvlink " {
		t.Errorf("unknown type = %q, want verbatim input", got)
	}
	if got := mapInterfaceType(""); got != "1000base-t" {
		t.Errorf("empty type = %q, want 1000base-t", got)
	}
}

func TestSupportedInterfaceSpecsDropsAndCountsUnsupported(t *testing.T) {
	specs := []interfaceSpec{
		{Name: "eth0", Type: "1000base-t"},
		{Name: "nv0", Type: "nvlink"},
		{Name: "hsn0", Type: "400gbase-x-qsfpdd"},
	}
	result := &LoadResult{}

	kept := supportedInterfaceSpecs(specs, "gpu-node", result)

	if len(kept) != 2 || kept[0].Name != "eth0" || kept[1].Name != "hsn0" {
		t.Errorf("kept = %+v, want eth0 then hsn0", kept)
	}
	if result.IfacesUnsupported != 1 {
		t.Errorf("IfacesUnsupported = %d, want 1", result.IfacesUnsupported)
	}
}
