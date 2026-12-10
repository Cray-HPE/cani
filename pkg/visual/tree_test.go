/*
 *
 *  MIT License
 *
 *  (C) Copyright 2024-2026 Hewlett Packard Enterprise Development LP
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
package visual

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
	"github.com/google/uuid"
)

func TestRenderTreeConnectors(t *testing.T) {
	roots := []TreeNode{
		{
			Label:  "root",
			Detail: "info",
			Children: []TreeNode{
				{Label: "child-a", Detail: "detail-a"},
				{
					Label:  "child-b",
					Detail: "detail-b",
					Children: []TreeNode{
						{Label: "grandchild-1"},
						{Label: "grandchild-2"},
					},
				},
			},
		},
	}

	var output bytes.Buffer
	options := TreeOptions{NoColor: true, Writer: &output}

	RenderTree(&output, roots, options)

	want := strings.Join([]string{
		"root info",
		"├── child-a detail-a",
		"└── child-b detail-b",
		"    ├── grandchild-1",
		"    └── grandchild-2",
		"",
	}, "\n")
	assertExactOutput(t, output.String(), want)
}

func TestRenderTreeVerticalContinuation(t *testing.T) {
	roots := []TreeNode{
		{
			Label: "top",
			Children: []TreeNode{
				{
					Label: "mid",
					Children: []TreeNode{
						{Label: "leaf"},
					},
				},
				{Label: "sibling"},
			},
		},
	}

	var output bytes.Buffer
	options := TreeOptions{NoColor: true, Writer: &output}

	RenderTree(&output, roots, options)

	want := strings.Join([]string{
		"top",
		"├── mid",
		"│   └── leaf",
		"└── sibling",
		"",
	}, "\n")
	assertExactOutput(t, output.String(), want)
}

func TestRenderTreeMultipleRoots(t *testing.T) {
	roots := []TreeNode{
		{Label: "root-a", Children: []TreeNode{{Label: "a-child"}}},
		{Label: "root-b", Children: []TreeNode{{Label: "b-child"}}},
	}

	var output bytes.Buffer
	options := TreeOptions{NoColor: true, Writer: &output}

	RenderTree(&output, roots, options)

	want := strings.Join([]string{
		"root-a",
		"└── a-child",
		"root-b",
		"└── b-child",
		"",
	}, "\n")
	assertExactOutput(t, output.String(), want)
}

func TestRenderTreeEmptyRoots(t *testing.T) {
	var output bytes.Buffer
	options := TreeOptions{NoColor: true, Writer: &output}

	RenderTree(&output, nil, options)

	assertExactOutput(t, output.String(), "")
}

func TestRenderTreeNoColorDisablesAnsiCodes(t *testing.T) {
	roots := []TreeNode{
		{Label: "r", Detail: "d", Children: []TreeNode{{Label: "c"}}},
	}

	var output bytes.Buffer
	options := TreeOptions{NoColor: true, Writer: &output}

	RenderTree(&output, roots, options)

	want := "r d\n└── c\n"
	assertExactOutput(t, output.String(), want)
	if strings.Contains(output.String(), ColorGray) || strings.Contains(output.String(), ColorReset) {
		t.Fatalf("NoColor=true emitted ANSI codes:\n%s", output.String())
	}
}

func TestRenderTreeColorEmitsAnsiCodes(t *testing.T) {
	roots := []TreeNode{
		{Label: "r", Detail: "d", Children: []TreeNode{{Label: "c"}}},
	}

	var output bytes.Buffer
	options := TreeOptions{NoColor: false, Writer: &output}

	RenderTree(&output, roots, options)

	want := "r " + ColorGray + "d" + ColorReset + "\n" +
		ColorGray + "└── " + ColorReset + "c\n"
	assertExactOutput(t, output.String(), want)
}

func TestRackToTreeNodeFillsUnitsUpFromTheRackPosition(t *testing.T) {
	inventory := sampleRackInventory()

	node := RackToTreeNode(inventory.Racks[sampleRackID], inventory, TreeFilter{NoColor: true, EmptyUs: true})

	rows := make([]string, 0, len(node.Children))
	for _, child := range node.Children {
		rows = append(rows, strings.TrimSpace(child.Label+" "+child.Detail))
	}
	want := strings.Join([]string{
		"● (device) U6 Leaf-1 | Aruba 8325",
		"● (device) U5 (empty)",
		"● (device) U4 Node-B | HPE DL360",
		"● (device) U3 (empty)",
		"● (device) U1-U2 Node-A | HPE DL360",
	}, "\n")
	assertExactOutput(t, strings.Join(rows, "\n"), want)
}

func TestBuildModuleTreeGroupsByPlacement(t *testing.T) {
	inv := devicetypes.NewInventory()
	dev, loc := uuid.New(), uuid.New()
	inv.Devices[dev] = &devicetypes.CaniDeviceType{ID: dev, Name: "cn-01"}
	inv.Locations[loc] = &devicetypes.CaniLocationType{ID: loc, Name: "lab"}
	modules := []*devicetypes.CaniModuleType{
		{ID: uuid.New(), Name: "nic-a", ParentDevice: dev, ModuleBayName: "PCIe1"},
		{ID: uuid.New(), Model: "CX4", Serial: "S", Location: loc},
		{ID: uuid.New(), Name: "lost"},
	}

	nodes := BuildModuleTree(modules, inv, TreeFilter{NoColor: true})
	if len(nodes) != 3 {
		t.Fatalf("roots = %d, want 3", len(nodes))
	}
	want := []struct{ label, detail, child string }{
		{"cn-01", "device", "bay:PCIe1 | nic-a"},
		{"lab", "location", "spare | CX4 (Serial: S)"},
		{"(unassigned)", "device", "bay: | lost"},
	}
	for i, w := range want {
		if nodes[i].Label != w.label || nodes[i].Detail != w.detail || len(nodes[i].Children) != 1 || !strings.Contains(nodes[i].Children[0].Label, w.child) {
			t.Errorf("root %d = {%q %q %v}, want {%q %q child containing %q}", i, nodes[i].Label, nodes[i].Detail, nodes[i].Children, w.label, w.detail, w.child)
		}
	}
}
