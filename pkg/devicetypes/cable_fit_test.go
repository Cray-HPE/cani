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
package devicetypes

import (
	"slices"
	"testing"
)

// TestConnectorFamilies_ReadTheVocabularyOfTheLibrary verifies the
// connector and interface vocabularies of the hardware library map to cage
// families, with breakout counts stripped and fibre, power and console
// types left outside every family.
//
// Why it matters: a wrong family would report a mismatch on every cable of
// that type; an unmapped one would miss the mismatch the rule exists for.
// Inputs: connector_type and interface type strings taken from the library.
// Outputs: the families listed.
// Data choice: "osfp-2xosfp" and "qsfp28-4xsfp28" are the breakout
// spellings in the library, and the second has an end in each of two
// families.
func TestConnectorFamilies_ReadTheVocabularyOfTheLibrary(t *testing.T) {
	cables := map[string][]ConnectorFamily{
		"sfpp-sfpp": {ConnectorFamilySFP}, "qsfp28": {ConnectorFamilyQSFP}, "qsfp28-qsfp28": {ConnectorFamilyQSFP},
		"osfp-2xosfp": {ConnectorFamilyOSFP}, "rj45": {ConnectorFamilyRJ45}, "rj45-rj45": {ConnectorFamilyRJ45},
		"qsfp112": {ConnectorFamilyQSFP}, "qsfp28-4xsfp28": {ConnectorFamilyQSFP, ConnectorFamilySFP},
		"mpo": nil, "lc-lc": nil, "c20-c13": nil, "": nil,
	}
	ports := map[InterfacesElemType]ConnectorFamily{
		"1000base-t": ConnectorFamilyRJ45, "10gbase-t": ConnectorFamilyRJ45, "100base-tx": ConnectorFamilyRJ45, "rj-45": ConnectorFamilyRJ45,
		"10gbase-x-sfpp": ConnectorFamilySFP, "25gbase-x-sfp28": ConnectorFamilySFP, "100gbase-x-qsfp28": ConnectorFamilyQSFP,
		"400gbase-x-qsfpdd": ConnectorFamilyQSFP, "200gbase-x-qsfp56": ConnectorFamilyQSFP, "400gbase-x-osfp": ConnectorFamilyOSFP,
		"iec-60320-c14": "", "other": "", "usb-a": "", "": "",
	}

	for in, want := range cables {
		if got := CableConnectorFamilies(in); !slices.Equal(got, want) {
			t.Errorf("CableConnectorFamilies(%q) = %v, want %v", in, got, want)
		}
	}
	for in, want := range ports {
		if got := PortConnectorFamily(in); got != want {
			t.Errorf("PortConnectorFamily(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestConnectorFits_JudgesACableByTheCageOfThePort verifies a cable fits a
// port of its own cage family and no other, whichever end of an asymmetric
// cable is asked about, and that a connector or a port of no family is not
// judged.
//
// Why it matters: this is the one question a caller asks of the rule. A
// "no" raises a notice on a cabling work order, so a wrong "no" teaches the
// people who read it to ignore the notice, and a wrong "yes" lets an SFP+
// DAC be recorded in a QSFP28 port.
// Inputs: connector types of cable types in the library against interface
// types of ports in the library.
// Outputs: whether each pair fits.
// Data choice: an SFP+ DAC in a QSFP28 port is the mistake the rule was
// written for; "qsfp28-4xsfp28" is asymmetric, so both of its ends are
// asked; an LC fibre and a power inlet are the two kinds left unjudged.
func TestConnectorFits_JudgesACableByTheCageOfThePort(t *testing.T) {
	tests := []struct {
		connector string
		port      InterfacesElemType
		want      bool
	}{
		{"sfpp-sfpp", "25gbase-x-sfp28", true},
		{"sfpp-sfpp", "100gbase-x-qsfp28", false},
		{"rj45", "1000base-t", true},
		{"rj45", "25gbase-x-sfp28", false},
		{"osfp-2xosfp", "400gbase-x-osfp", true},
		{"osfp-2xosfp", "400gbase-x-qsfpdd", false},
		{"qsfp28-4xsfp28", "100gbase-x-qsfp28", true},
		{"qsfp28-4xsfp28", "25gbase-x-sfp28", true},
		{"qsfp28-4xsfp28", "400gbase-x-osfp", false},
		{"lc-lc", "100gbase-x-qsfp28", true},
		{"qsfp28", "iec-60320-c14", true},
		{"", "", true},
	}

	for _, tt := range tests {
		if got := ConnectorFits(tt.connector, tt.port); got != tt.want {
			t.Errorf("ConnectorFits(%q, %q) = %v, want %v", tt.connector, tt.port, got, tt.want)
		}
	}
}
