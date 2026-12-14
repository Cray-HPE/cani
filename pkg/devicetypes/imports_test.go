package devicetypes

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestPackageImportsNothingFromInternal verifies this package depends on no
// package under cani's internal tree.
//
// Why it matters: this package is the portable model. A path, config or CLI
// decision that reaches it through an internal import ties every user of the
// model to one application's choices. What the model needs from the
// application is passed in, as LoadOptions.ReposDir is.
// Inputs: the import lists of the package's own non-test files.
func TestPackageImportsNothingFromInternal(t *testing.T) {
	const internal = "github.com/Cray-HPE/cani/internal/"
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading package directory: %v", err)
	}
	fset := token.NewFileSet()

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			if strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), internal) {
				t.Errorf("%s imports %s", name, imp.Path.Value)
			}
		}
	}
}
