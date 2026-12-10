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
	"testing"

	"github.com/Cray-HPE/cani/internal/cli"
)

func TestRejectFlags_NamesTheFlagAndTheCommand(t *testing.T) {
	// Arrange.
	root := &cli.Command{Use: "cani"}
	add := &cli.Command{Use: "add"}
	metadata := &cli.Command{Use: "metadata <kind>"}
	root.AddCommand(add)
	add.AddCommand(metadata)
	metadata.Flags().StringArray("tag", nil, "tags")
	metadata.Flags().String("status", "", "status")
	if err := metadata.Flags().Set("tag", "audit"); err != nil {
		t.Fatalf("set --tag: %v", err)
	}

	// Act.
	refused := RejectFlags(metadata, "status", "tag")
	unset := RejectFlags(metadata, "status")
	unknown := RejectFlags(metadata, "no-such-flag")

	// Assert.
	if want := `--tag does not apply to "cani add metadata"`; refused == nil || refused.Error() != want {
		t.Errorf("RejectFlags(status, tag) = %v, want %s", refused, want)
	}
	if unset != nil || unknown != nil {
		t.Errorf("unset flag error = %v, unregistered flag error = %v, want nil for both", unset, unknown)
	}
}
