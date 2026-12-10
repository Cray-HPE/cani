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

package lint

import "strings"

// rootPath is how a path names the root itself.
const rootPath = "."

// Within reports whether a file or a directory, by its slash-separated path
// under the root, is one of paths or lies under one: what a reading told to
// read paths reads. No paths is the whole root, and so is the path ".".
func Within(paths []string, name string) bool {
	if len(paths) == 0 {
		return true
	}
	for _, under := range paths {
		if under == rootPath || name == under || strings.HasPrefix(name, under+"/") {
			return true
		}
	}
	return false
}

// Toward reports whether a walk from the root has to enter a directory to
// reach paths: the directory lies within them, or holds one of them.
func Toward(paths []string, dir string) bool {
	if dir == rootPath || Within(paths, dir) {
		return true
	}
	for _, under := range paths {
		if strings.HasPrefix(under, dir+"/") {
			return true
		}
	}
	return false
}
