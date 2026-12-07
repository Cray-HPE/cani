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

// FindMatchingModule returns the stored module an incoming module would be
// merged onto: one sharing an external ID, else the one module sharing its
// identity (asset tag, or serial on the same type), else the first sharing
// its name. It is the rule MergeModules applies, exposed so a caller can
// tell a module the inventory already holds from a new one before merging.
// Nil when nothing matches; an error when the identity names two stored
// modules, which the merge refuses as well.
func (inv *Inventory) FindMatchingModule(incoming *CaniModuleType) (*CaniModuleType, error) {
	if inv == nil || incoming == nil {
		return nil, nil
	}
	id, matched, err := inv.matchModule(incoming)
	if err != nil || !matched {
		return nil, err
	}
	return inv.Modules[id], nil
}
