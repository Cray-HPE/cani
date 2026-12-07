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
package validate

import (
	"fmt"
	"log"

	"github.com/Cray-HPE/cani/pkg/devicetypes"
)

// Role checks the role an add or an update gives an object of the content
// type against the inventory (devicetypes.Inventory.CheckLabels). A role the
// metadata catalog rules out is an error that says how to register it. A
// role that is new to the inventory is accepted and logged as new, because a
// misspelt role looks the same. An empty role is not checked.
func Role(inv *devicetypes.Inventory, contentType, role string) error {
	if inv == nil || role == "" {
		return nil
	}
	notices, err := inv.CheckLabels(contentType, role, "")
	if err != nil {
		return fmt.Errorf("%w; to use it, register it first: cani alpha add metadata role %q --content-types %s", err, role, contentType)
	}
	for _, notice := range notices {
		log.Printf("Note: %s", notice)
	}
	return nil
}
