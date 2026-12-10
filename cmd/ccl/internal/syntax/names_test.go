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

package syntax

import (
	"go/ast"
	"maps"
	"slices"
	"testing"
)

func TestAddLeavesTheBlankIdentifierOut(t *testing.T) {
	names := NameSet{}

	names.Add(Blank)
	names.Add("inventory")

	if want := (NameSet{"inventory": true}); !maps.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestAddIdentsAddsTheNameOfEach(t *testing.T) {
	names := NameSet{}

	names.AddIdents([]*ast.Ident{ast.NewIdent("first"), ast.NewIdent(Blank), ast.NewIdent("second")})

	if want := (NameSet{"first": true, "second": true}); !maps.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestAbsorbReportsWhetherANameWasNew(t *testing.T) {
	cases := []struct {
		name    string
		other   NameSet
		wantNew bool
		want    NameSet
	}{
		{"names it holds already", NameSet{"held": true}, false, NameSet{"held": true}},
		{"a name it does not hold", NameSet{"held": true, "new": true}, true, NameSet{"held": true, "new": true}},
		{"no names", NameSet{}, false, NameSet{"held": true}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			names := NameSet{"held": true}

			grew := names.Absorb(testCase.other)

			if grew != testCase.wantNew || !maps.Equal(names, testCase.want) {
				t.Errorf("Absorb = %v and names = %v, want %v and %v", grew, names, testCase.wantNew, testCase.want)
			}
		})
	}
}

func TestUnionLeavesBothSetsAsTheyWere(t *testing.T) {
	left, right := NameSet{"left": true}, NameSet{"right": true}

	both := left.Union(right)

	if want := (NameSet{"left": true, "right": true}); !maps.Equal(both, want) {
		t.Errorf("union = %v, want %v", both, want)
	}
	if len(left) != 1 || len(right) != 1 {
		t.Errorf("left = %v and right = %v, want each as it was", left, right)
	}
}

func TestIdentExprsKeepsTheOrder(t *testing.T) {
	first, second := ast.NewIdent("first"), ast.NewIdent("second")

	exprs := IdentExprs([]*ast.Ident{first, second})

	if !slices.Equal(exprs, []ast.Expr{first, second}) {
		t.Errorf("exprs = %v, want the two identifiers in order", exprs)
	}
}
