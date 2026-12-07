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

// LabelRefusal is the error for a role or a status the inventory refuses
// (LabelCatalog). It carries what was refused and for which kind of object,
// so that a caller can say how to register the name.
type LabelRefusal struct {
	// Label is what the name is: "role" or "status".
	Label string
	// Name is the role or the status refused.
	Name string
	// ContentType is the kind of object it was refused for, qualified
	// ("dcim.device").
	ContentType string
	reason      string
}

// Error returns why the name was refused.
func (r *LabelRefusal) Error() string { return r.reason }

// LabelRefusals returns the refusals an error holds, however they were
// wrapped and joined, in the order the error reports them. A merge refuses
// every role and status it cannot accept in one error; this lists them.
func LabelRefusals(err error) []*LabelRefusal {
	switch held := err.(type) {
	case *LabelRefusal:
		return []*LabelRefusal{held}
	case interface{ Unwrap() []error }:
		var refusals []*LabelRefusal
		for _, inner := range held.Unwrap() {
			refusals = append(refusals, LabelRefusals(inner)...)
		}
		return refusals
	case interface{ Unwrap() error }:
		return LabelRefusals(held.Unwrap())
	}
	return nil
}
