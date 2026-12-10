package devicetypes

// Test coverage for classify_interactive.go
//
// | Function                 | Happy-path test                  | Failure / edge test            |
// |--------------------------|----------------------------------|--------------------------------|
// | searchSlugs              | TestSearchSlugsCaseInsensitive   | TestSearchSlugsNoResults       |
// | colorFuncs               | TestColorFuncsNoColor            | TestColorFuncsWithColor        |
// | selectSuggestion         | TestSelectSuggestion             | TestSelectSuggestion           |
// | resolveSlugInput         | TestResolveSlugInput             | TestResolveSlugInput           |
// | readTypeSelection        | TestReadTypeSelection            | TestReadTypeSelectionReadError |
// | promptSearch             | TestPromptSearch                 | TestPromptSearch               |
// | handleSearchSelection    | TestHandleSearchSelection        | -                              |
// | printUnclassifiedDevice  | TestPrintUnclassifiedDevice      | -                              |
// | printTypeSuggestions     | TestPrintTypeSuggestions         | TestPrintTypeSuggestions       |
// | printProviderMetadata    | TestPrintProviderMetadata        | TestPrintProviderMetadata      |
// | PromptForDeviceType      | TestPromptForDeviceTypeSkip      | -                              |

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// ---------- searchSlugs ----------

func TestSearchSlugsCaseInsensitive(t *testing.T) {
	// Register a device type so GetAllSlugs has at least this slug.
	RegisterDeviceType(CaniDeviceType{
		Slug:         "test-classify-interactive-device",
		Model:        "Interactive Test",
		Manufacturer: "TestCo",
	})
	defer func() { delete(allDeviceTypes, "test-classify-interactive-device") }()

	// Search with different casing.
	results := searchSlugs("CLASSIFY-INTERACTIVE", 10)
	found := false
	for _, slug := range results {
		if slug == "test-classify-interactive-device" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("searchSlugs(\"CLASSIFY-INTERACTIVE\") did not find expected slug, got %v", results)
	}
}

func TestSearchSlugsNoResults(t *testing.T) {
	results := searchSlugs("zzz-absolutely-no-match-zzz", 10)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d: %v", len(results), results)
	}
}

// ---------- colorFuncs ----------

func TestColorFuncsNoColor(t *testing.T) {
	cyan, yellow, green, gray, bold := colorFuncs(true)

	// When noColor is true, all functions should return the input unchanged.
	input := "hello"
	for name, fn := range map[string]func(string) string{
		"cyan": cyan, "yellow": yellow, "green": green,
		"gray": gray, "bold": bold,
	} {
		got := fn(input)
		if got != input {
			t.Errorf("colorFuncs(noColor=true).%s(%q) = %q, want %q", name, input, got, input)
		}
	}
}

func TestColorFuncsWithColor(t *testing.T) {
	cyan, yellow, green, gray, bold := colorFuncs(false)

	// When noColor is false, functions should wrap with ANSI escape codes.
	input := "test"
	for name, fn := range map[string]func(string) string{
		"cyan": cyan, "yellow": yellow, "green": green,
		"gray": gray, "bold": bold,
	} {
		got := fn(input)
		if !strings.Contains(got, input) {
			t.Errorf("colorFuncs(noColor=false).%s(%q) = %q, missing input text", name, input, got)
		}
		if !strings.Contains(got, "\033[") {
			t.Errorf("colorFuncs(noColor=false).%s(%q) = %q, missing ANSI escape", name, input, got)
		}
	}
}

// ---------- interactive I/O helpers ----------

// withTestSlugs registers a few deterministic device-type slugs on top of the
// embedded library and removes exactly those slugs when the test finishes, so
// the shared registry is left untouched for other tests. It returns the slugs
// it registered so callers can drive lookups by slug.
func withTestSlugs(t *testing.T) []string {
	t.Helper()
	slugs := []string{"acme-server", "acme-switch", "globex-blade"}
	for _, s := range slugs {
		RegisterDeviceType(CaniDeviceType{Slug: s, Manufacturer: "Acme", Model: s})
	}
	t.Cleanup(func() {
		for _, s := range slugs {
			delete(allDeviceTypes, s)
		}
	})
	return slugs
}

// noColorFuncs returns the identity coloring closures used by helpers under
// test, matching what colorFuncs(true) produces.
func noColorFuncs() (cyan, yellow, green, gray, bold func(string) string) {
	return colorFuncs(true)
}

func TestSelectSuggestion(t *testing.T) {
	suggestions := []MatchResult{{Slug: "first", Score: 90}, {Slug: "second", Score: 80}}
	cases := []struct {
		input    string
		wantSlug string
		wantOK   bool
	}{
		{"1", "first", true},
		{"2", "second", true},
		{"3", "", false},
		{"0", "", false},
		{"x", "", false},
	}
	for _, tc := range cases {
		slug, ok := selectSuggestion(tc.input, suggestions)
		if slug != tc.wantSlug || ok != tc.wantOK {
			t.Errorf("selectSuggestion(%q) = (%q,%v), want (%q,%v)", tc.input, slug, ok, tc.wantSlug, tc.wantOK)
		}
	}
}

func TestResolveSlugInput(t *testing.T) {
	withTestSlugs(t)
	_, _, green, _, _ := noColorFuncs()
	suggestions := []MatchResult{{Slug: "from-menu", Score: 90}}

	var sb strings.Builder
	if slug, ok := resolveSlugInput(&sb, "1", suggestions, green); !ok || slug != "from-menu" {
		t.Errorf("numeric resolveSlugInput = (%q,%v), want (from-menu,true)", slug, ok)
	}
	if !strings.Contains(sb.String(), "from-menu") {
		t.Errorf("expected confirmation to mention slug, got %q", sb.String())
	}

	sb.Reset()
	if slug, ok := resolveSlugInput(&sb, "acme-server", suggestions, green); !ok || slug != "acme-server" {
		t.Errorf("direct-slug resolveSlugInput = (%q,%v), want (acme-server,true)", slug, ok)
	}

	sb.Reset()
	if slug, ok := resolveSlugInput(&sb, "nope", suggestions, green); ok || slug != "" {
		t.Errorf("unknown resolveSlugInput = (%q,%v), want (\"\",false)", slug, ok)
	}
	if sb.String() != "" {
		t.Errorf("expected no output for unknown input, got %q", sb.String())
	}
}

func TestReadTypeSelection(t *testing.T) {
	slugs := withTestSlugs(t)
	_, _, green, _, _ := noColorFuncs()
	suggestions := []MatchResult{{Slug: slugs[0], Score: 90}}

	read := func(input string) (string, string) {
		t.Helper()
		var sb strings.Builder
		r := bufio.NewReader(strings.NewReader(input))
		got, err := readTypeSelection(&sb, r, suggestions, true, green)
		if err != nil {
			t.Fatalf("readTypeSelection(%q) error: %v", input, err)
		}
		return got, sb.String()
	}

	if got, _ := read("k\n"); got != "" {
		t.Errorf("skip input = %q, want empty", got)
	}
	if got, _ := read("1\n"); got != slugs[0] {
		t.Errorf("numeric input = %q, want %q", got, slugs[0])
	}
	got, out := read("garbage\n1\n")
	if got != slugs[0] {
		t.Errorf("retry input = %q, want %q", got, slugs[0])
	}
	if !strings.Contains(out, "Invalid input") {
		t.Errorf("expected 'Invalid input' message, got %q", out)
	}
	if got, _ := read("s\nacme\n1\n"); got == "" {
		t.Error("search input returned empty, want a slug")
	}
}

func TestReadTypeSelectionReadError(t *testing.T) {
	_, _, green, _, _ := noColorFuncs()
	r := bufio.NewReader(strings.NewReader(""))
	got, err := readTypeSelection(nil, r, nil, true, green)
	if err == nil {
		t.Fatal("expected error on EOF, got nil")
	}
	if got != "" {
		t.Errorf("got slug %q on error, want empty", got)
	}
}

func TestPromptSearch(t *testing.T) {
	withTestSlugs(t)

	search := func(input string) string {
		t.Helper()
		var sb strings.Builder
		r := bufio.NewReader(strings.NewReader(input))
		got, err := promptSearch(&sb, r, true)
		if err != nil {
			t.Fatalf("promptSearch(%q) error: %v", input, err)
		}
		return got
	}

	if got := search("\n"); got != "" {
		t.Errorf("empty query = %q, want empty", got)
	}
	if got := search("zzznomatch\n"); got != "" {
		t.Errorf("no-match query = %q, want empty", got)
	}
	if got := search("acme\n1\n"); got == "" {
		t.Error("matched query + select 1 returned empty, want a slug")
	}
	if got := search("acme\nk\n"); got != "" {
		t.Errorf("matched query + skip = %q, want empty", got)
	}
	if got := search("acme\n99\n"); got != "" {
		t.Errorf("matched query + out-of-range = %q, want empty", got)
	}
}

func TestHandleSearchSelection(t *testing.T) {
	withTestSlugs(t)
	_, _, green, _, _ := noColorFuncs()
	var sb strings.Builder
	r := bufio.NewReader(strings.NewReader("acme\n1\n"))
	slug, err := handleSearchSelection(&sb, r, true, green)
	if err != nil {
		t.Fatalf("handleSearchSelection error: %v", err)
	}
	if slug == "" {
		t.Fatal("expected a slug, got empty")
	}
	if !strings.Contains(sb.String(), slug) {
		t.Errorf("expected confirmation to contain %q, got %q", slug, sb.String())
	}
}

func TestPrintUnclassifiedDevice(t *testing.T) {
	cyan, _, _, gray, bold := noColorFuncs()
	device := UnclassifiedDevice{
		Name:          "x3000c0s1b0n0",
		DeviceType:    "node",
		Status:        "Active",
		Role:          "Compute",
		Model:         "R272",
		Manufacturer:  "Gigabyte",
		ChildrenCount: 2,
		ProviderMetadata: map[string]any{
			"csm": map[string]any{"xname": "x3000c0s1b0n0", "role": "Compute"},
		},
	}
	var sb strings.Builder
	printUnclassifiedDevice(&sb, device, cyan, gray, bold)
	out := sb.String()
	for _, want := range []string{"x3000c0s1b0n0", "R272", "Gigabyte", "Compute", "csm"} {
		if !strings.Contains(out, want) {
			t.Errorf("printUnclassifiedDevice output missing %q:\n%s", want, out)
		}
	}
}

func TestPrintTypeSuggestions(t *testing.T) {
	_, yellow, _, gray, bold := noColorFuncs()

	var sb strings.Builder
	printTypeSuggestions(&sb, []MatchResult{{Slug: "acme-server", Score: 95}, {Slug: "acme-switch", Score: 60}}, yellow, gray, bold)
	out := sb.String()
	if !strings.Contains(out, "[1]") || !strings.Contains(out, "acme-server") {
		t.Errorf("expected numbered suggestion list, got %q", out)
	}

	var empty strings.Builder
	printTypeSuggestions(&empty, nil, yellow, gray, bold)
	if !strings.Contains(empty.String(), "No suggestions found") {
		t.Errorf("expected empty-state message, got %q", empty.String())
	}
}

func TestPrintProviderMetadata(t *testing.T) {
	_, _, _, gray, _ := noColorFuncs()

	var empty strings.Builder
	printProviderMetadata(&empty, nil, gray)
	if empty.String() != "" {
		t.Errorf("nil metadata produced output: %q", empty.String())
	}

	var ok strings.Builder
	printProviderMetadata(&ok, map[string]any{
		"ochami": map[string]any{"xname": "x1", "ip": "10.0.0.1"},
		"csm":    map[string]any{"xname": "x1", "class": "River"},
	}, gray)
	want := "  csm:  class=River, xname=x1\n  ochami:  ip=10.0.0.1, xname=x1\n"
	if ok.String() != want {
		t.Errorf("output = %q, want %q", ok.String(), want)
	}

	var nonMap strings.Builder
	printProviderMetadata(&nonMap, map[string]any{"csm": "not-a-map"}, gray)
	if nonMap.String() != "" {
		t.Errorf("non-map provider value produced output: %q", nonMap.String())
	}

	var nested strings.Builder
	printProviderMetadata(&nested, map[string]any{"hpcm": map[string]any{"location": map[string]any{"rack": 1}}}, gray)
	if nested.String() != "" {
		t.Errorf("bucket holding only a nested map produced output: %q", nested.String())
	}
}

func TestPromptForDeviceTypeSkip(t *testing.T) {
	withTestSlugs(t)
	var sb strings.Builder
	device := UnclassifiedDevice{Name: "unknown-node", Model: "ZZ9"}
	opts := ClassifyOptions{NoColor: true, Writer: &sb, Reader: strings.NewReader("k\n")}

	slug, err := PromptForDeviceType(device, opts)
	if err != nil {
		t.Fatalf("PromptForDeviceType error: %v", err)
	}
	if slug != "" {
		t.Errorf("skip returned slug %q, want empty", slug)
	}
	if !strings.Contains(sb.String(), "Unclassified Device") || !strings.Contains(sb.String(), "unknown-node") {
		t.Errorf("expected header and device name in output, got %q", sb.String())
	}
}

func TestClassifyOptionsWriterReaderDefaults(t *testing.T) {
	var opts ClassifyOptions
	if opts.writer() != os.Stdout {
		t.Error("writer() should default to os.Stdout when Writer is nil")
	}
	if opts.reader() != os.Stdin {
		t.Error("reader() should default to os.Stdin when Reader is nil")
	}
}
