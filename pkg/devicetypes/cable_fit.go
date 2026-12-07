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
	"regexp"
	"slices"
	"strings"
)

// A cable's connectors must fit the cages of the ports it joins. The
// hardware library knows both a cable type's connector type and each port's
// interface type, so a mismatch, an SFP+ DAC recorded in a QSFP28 port, can
// be seen from the inventory alone. Such a link can exist only through an
// adapter, which the model has no field for, so the rule is offered to a
// caller that can tell, and is not enforced when a cable is added or merged.

// ConnectorFamily groups connector and interface types by the cage they
// share. Types outside every family (fibre, power, console) are not
// checked, because what they plug into is a transceiver or a socket the
// library does not model per port.
type ConnectorFamily string

// The cages a connector seats in.
const (
	ConnectorFamilyRJ45 ConnectorFamily = "RJ45"
	ConnectorFamilySFP  ConnectorFamily = "SFP"
	ConnectorFamilyQSFP ConnectorFamily = "QSFP"
	ConnectorFamilyOSFP ConnectorFamily = "OSFP"
)

// connectorFamilies maps a connector token, as a cable type's connector_type
// spells one end, to its family.
var connectorFamilies = map[string]ConnectorFamily{
	"rj45": ConnectorFamilyRJ45,
	"sfp":  ConnectorFamilySFP, "sfpp": ConnectorFamilySFP, "sfp28": ConnectorFamilySFP, "sfp56": ConnectorFamilySFP,
	"qsfp": ConnectorFamilyQSFP, "qsfpp": ConnectorFamilyQSFP, "qsfp28": ConnectorFamilyQSFP, "qsfp56": ConnectorFamilyQSFP,
	"qsfpdd": ConnectorFamilyQSFP, "qsfp112": ConnectorFamilyQSFP,
	"osfp": ConnectorFamilyOSFP,
}

// breakoutCount is the count in front of a breakout end ("2xosfp").
var breakoutCount = regexp.MustCompile(`^\d+x`)

// CableConnectorFamilies returns the families of a cable's two ends from its
// connector type: one token for a symmetric cable ("qsfp28"), two joined by
// a hyphen otherwise ("sfpp-sfpp", "osfp-2xosfp"). Nil when the cable's
// connectors belong to no family.
func CableConnectorFamilies(connectorType string) []ConnectorFamily {
	var families []ConnectorFamily
	for _, token := range strings.SplitN(strings.ToLower(connectorType), "-", 2) {
		if f, ok := connectorFamilies[breakoutCount.ReplaceAllString(token, "")]; ok && !slices.Contains(families, f) {
			families = append(families, f)
		}
	}
	return families
}

// PortConnectorFamily returns the family of an interface type by the cage
// its name ends in ("100gbase-x-qsfp28" is QSFP, "1000base-t" is RJ45), or
// "" when the type names no cage.
func PortConnectorFamily(interfaceType InterfacesElemType) ConnectorFamily {
	t := strings.ToLower(string(interfaceType))
	if t == "rj-45" || strings.HasSuffix(t, "base-t") || strings.HasSuffix(t, "base-tx") {
		return ConnectorFamilyRJ45
	}
	if i := strings.LastIndex(t, "-"); i >= 0 {
		return connectorFamilies[t[i+1:]]
	}
	return ""
}

// ConnectorFits reports whether a cable with the given connector type can
// seat in a port of the given interface type. The cable's two families are
// taken as a set, so an asymmetric cable fits whichever way its ends were
// recorded. A connector or a port outside every family is not judged, and
// fits.
func ConnectorFits(connectorType string, interfaceType InterfacesElemType) bool {
	families := CableConnectorFamilies(connectorType)
	port := PortConnectorFamily(interfaceType)
	return len(families) == 0 || port == "" || slices.Contains(families, port)
}
