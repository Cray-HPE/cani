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
package transform

import (
	"strings"
	"testing"

	nautobotapi "github.com/Cray-HPE/cani/pkg/nautobot"
	"github.com/google/uuid"
)

func TestMapCustomFields_NamesUnmodelledAttributesWithoutValues(t *testing.T) {
	fieldID := uuid.New()
	raw := rawCustomField(fieldID, "tier", "select", "dcim.device")
	minimum, maximum := int64(4242), int64(9191)
	advanced := true
	raw.ValidationMinimum, raw.ValidationMaximum = &minimum, &maximum
	raw.ValidationRegex, raw.Grouping = strPtr("^SENTINEL-RE$"), strPtr("SENTINEL-GROUP")
	raw.AdvancedUi = &advanced
	raw.FilterLogic = &struct {
		Label *nautobotapi.CustomFieldFilterLogicLabel `json:"label,omitempty"`
		Value *nautobotapi.CustomFieldFilterLogicValue `json:"value,omitempty"`
	}{Value: filterLogic("exact")}
	raw.ScopeFilter = map[string]interface{}{"SENTINEL-SCOPE": "x"}
	choices := []nautobotapi.CustomFieldChoice{rawChoice(fieldID, "low", 1), rawChoice(fieldID, "high", 2)}

	defs, warnings := MapCustomFields([]nautobotapi.CustomField{raw}, choices)

	if len(defs) != 1 {
		t.Fatalf("defs = %+v, want the definition imported", defs)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one", warnings)
	}
	for _, name := range []string{"validation_minimum", "validation_maximum", "validation_regex", "filter_logic", "grouping", "advanced_ui", "scope_filter", "choice weights"} {
		if !strings.Contains(warnings[0], name) {
			t.Errorf("warning %q does not name %s", warnings[0], name)
		}
	}
	for _, value := range []string{"4242", "9191", "SENTINEL", "exact"} {
		if strings.Contains(warnings[0], value) {
			t.Errorf("warning %q discloses the value %q", warnings[0], value)
		}
	}
}

func TestMapCustomFields_DefaultAttributesAreNotReported(t *testing.T) {
	fieldID := uuid.New()
	raw := rawCustomField(fieldID, "tier", "select", "dcim.device")
	advanced := false
	raw.AdvancedUi, raw.ValidationRegex, raw.Grouping = &advanced, strPtr(""), strPtr("")
	raw.FilterLogic = &struct {
		Label *nautobotapi.CustomFieldFilterLogicLabel `json:"label,omitempty"`
		Value *nautobotapi.CustomFieldFilterLogicValue `json:"value,omitempty"`
	}{Value: filterLogic("loose")}
	raw.ScopeFilter = map[string]interface{}{}
	choices := []nautobotapi.CustomFieldChoice{rawChoice(fieldID, "low", 100), rawChoice(fieldID, "high", 200)}

	_, warnings := MapCustomFields([]nautobotapi.CustomField{raw}, choices)

	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func filterLogic(value string) *nautobotapi.CustomFieldFilterLogicValue {
	v := nautobotapi.CustomFieldFilterLogicValue(value)
	return &v
}
