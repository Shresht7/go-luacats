package luacats

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTypeIncludesMethodsFromOtherFiles(t *testing.T) {
	packageDir := t.TempDir()

	files := map[string]string{
		"point.go": `package api

// Point represents a position.
type Point struct {
	X int
}
`,
		"point_methods.go": `package api

// Move shifts the point.
func (p *Point) Move(dx int) {}
`,
		"widget.go": `package api

type Widget struct {
	Name string
}

func (w *Widget) Rename(name string) {}

func helper() {}
`,
	}

	for name, content := range files {
		path := filepath.Join(packageDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Point", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Point represents a position.\n" +
		"---@class Point\n" +
		"---@field X integer\n" +
		"local Point = {}\n\n" +
		"--- Move shifts the point.\n" +
		"---@param dx integer\n" +
		"function Point:Move(dx) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolRespectsBuildConstraints(t *testing.T) {
	packageDir := t.TempDir()
	files := map[string]string{
		"point.go":    "package api\n\ntype Point struct{}\n",
		"included.go": "//go:build " + build.Default.GOOS + "\n\npackage api\n\nfunc (Point) Move() {}\n",
		"excluded.go": "//go:build !" + build.Default.GOOS + "\n\npackage other\n\ntype Point struct{}\n",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(packageDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Point", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Point\n" +
		"local Point = {}\n\n" +
		"function Point:Move() end\n\n"
	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolRejectsPackageMismatch(t *testing.T) {
	packageDir := t.TempDir()
	files := map[string]string{
		"a.go": "package api\n\ntype Point struct{}\n",
		"b.go": "package other\n",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(packageDir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var output bytes.Buffer
	err := GenerateSymbol(packageDir, "Point", &output)
	want := fmt.Sprintf("package mismatch in %s: got other, want api", filepath.Join(packageDir, "b.go"))
	if err == nil || err.Error() != want {
		t.Fatalf("got error %v, want %q", err, want)
	}
	if output.Len() != 0 {
		t.Fatalf("output should be empty: %q", output.String())
	}
}

func TestGenerateTypeReturnsWriteError(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

type Point struct{}
`
	if err := os.WriteFile(filepath.Join(packageDir, "point.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	writeErr := errors.New("write failed")
	err := GenerateSymbol(packageDir, "Point", failingWriter{err: writeErr})
	if !errors.Is(err, writeErr) {
		t.Fatalf("got error %v, want %v", err, writeErr)
	}
}

func TestGenerateSymbolConstants(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

// Grouped values.
const (
	// First value.
	First = 1
	Second = 2
	Third, Fourth = 3, 4
	Fifth, Sixth
)

const Label = "api"
const Enabled = true
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		symbol string
		want   string
	}{
		{
			symbol: "First",
			want:   "---@meta\n\n--- First value.\n---@type integer\nFirst = 1\n\n",
		},
		{
			symbol: "Second",
			want:   "---@meta\n\n--- Grouped values.\n---@type integer\nSecond = 2\n\n",
		},
		{
			symbol: "Fourth",
			want:   "---@meta\n\n--- Grouped values.\n---@type integer\nFourth = 4\n\n",
		},
		{
			symbol: "Sixth",
			want:   "---@meta\n\n--- Grouped values.\n---@type integer\nSixth = 4\n\n",
		},
		{
			symbol: "Label",
			want:   "---@meta\n\n---@type string\nLabel = \"api\"\n\n",
		},
		{
			symbol: "Enabled",
			want:   "---@meta\n\n---@type boolean\nEnabled = true\n\n",
		},
	}

	for _, test := range tests {
		t.Run(test.symbol, func(t *testing.T) {
			var output bytes.Buffer
			if err := GenerateSymbol(packageDir, test.symbol, &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("generated output:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestGenerateSymbolRejectsUnsupportedConstant(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

const Existing = 1
const Alias = Existing
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	err := GenerateSymbol(packageDir, "Alias", &output)
	if err == nil || !strings.Contains(err.Error(), "constant Alias has an unsupported value") {
		t.Fatalf("got error %v, want unsupported-constant error", err)
	}
	if output.Len() != 0 {
		t.Fatalf("output should be empty, got %q", output.String())
	}
}

func TestGenerateSymbolFunction(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

// Double doubles a value.
func Double(x int) int {
	return x * 2
}

func Other() {}

type Widget struct{}

func (w *Widget) Double(x int) int {
	return x * 2
}
`

	path := filepath.Join(packageDir, "api.go")
	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Double", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Double doubles a value.\n" +
		"---@param x integer\n" +
		"---@return integer\n" +
		"function Double(x) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}

}

func TestGenerateSymbolMethod(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

type Widget struct{}

// Save stores the widget
func (w *Widget) Save(path string) error {
	return nil
}

func (w *Widget) Reset() {}

type Other struct {}

func (o *Other) Save (path string) error {
	return nil
}
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Widget.Save", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Save stores the widget\n" +
		"---@param path string\n" +
		"---@return any\n" +
		"function Widget:Save(path) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolInterface(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api
	
// Notifier sends messages
type Notifier interface {
	Notify(message string) bool
	private()
}
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Notifier", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Notifier sends messages\n" +
		"---@class Notifier\n" +
		"local Notifier = {}\n\n" +
		"---@param message string\n" +
		"---@return boolean\n" +
		"function Notifier:Notify(message) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolTypeAlias(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api
	
// Status describes the current state
type Status int
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Status", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Status describes the current state\n" +
		"---@alias Status integer\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolGroupedTypeComments(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

// Collection types.
type (
	// Names is a list of names.
	Names []string

	Lookup map[string]int
)
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		symbol string
		want   string
	}{
		{
			symbol: "Names",
			want:   "---@meta\n\n--- Names is a list of names.\n---@alias Names string[]\n\n",
		},
		{
			symbol: "Lookup",
			want:   "---@meta\n\n--- Collection types.\n---@alias Lookup table<string,integer>\n\n",
		},
	}

	for _, test := range tests {
		t.Run(test.symbol, func(t *testing.T) {
			var output bytes.Buffer
			if err := GenerateSymbol(packageDir, test.symbol, &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("generated output:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestGenerateSymbolCompositeTypeAliases(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api
	
type Names []string
type Lookup map[string]int
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		symbol string
		want   string
	}{
		{
			symbol: "Names",
			want:   "---@meta\n\n---@alias Names string[]\n\n",
		},
		{
			symbol: "Lookup",
			want:   "---@meta\n\n---@alias Lookup table<string,integer>\n\n",
		},
	}

	for _, test := range tests {
		t.Run(test.symbol, func(t *testing.T) {
			var output bytes.Buffer
			if err := GenerateSymbol(packageDir, test.symbol, &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != test.want {
				t.Fatalf("generated output:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestGenerateSymbolNamedTypeMethod(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

// Status represents a status code.
type Status int

// String formats the status.
func (s Status) String() string {
	return ""
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Status", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Status represents a status code.\n" +
		"---@alias Status integer\n\n" +
		"--- String formats the status.\n" +
		"---@return string\n" +
		"function Status:String() end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolIotaConstant(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

const (
	_ = iota
	MTInfo
	MTWarning
)
`

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "MTWarning", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n---@type integer\nMTWarning = 2\n\n"
	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolPromotedStructFieldFromAnotherFile(t *testing.T) {
	packageDir := t.TempDir()

	innerSource := `package api

type Inner struct {
	ID int
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "inner.go"), []byte(innerSource), 0644); err != nil {
		t.Fatal(err)
	}

	outerSource := `package api

type Outer struct {
	Inner
	Name string
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "outer.go"), []byte(outerSource), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Outer", &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Outer\n" +
		"---@field ID integer\n" +
		"---@field Name string\n" +
		"local Outer = {}\n\n"
	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateSymbolPromotedStructMethodsFromAnotherFile(t *testing.T) {
	packageDir := t.TempDir()

	innerSource := `package api

type inner struct{}

func (inner) Value() int {
	return 0
}

func (*inner) Pointer() {}
`
	if err := os.WriteFile(filepath.Join(packageDir, "inner.go"), []byte(innerSource), 0644); err != nil {
		t.Fatal(err)
	}

	outerSource := `package api

type Outer struct {
	inner
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "outer.go"), []byte(outerSource), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Outer", &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"function Outer:Value() end",
		"function Outer:Pointer() end",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q:\n%s", want, got)
		}
	}
}

func TestGenerateSymbolEmbeddedInterfaceFromAnotherFile(t *testing.T) {
	packageDir := t.TempDir()

	bases := `package api

type first interface {
	First()
}

type second interface {
	Second()
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "bases.go"), []byte(bases), 0644); err != nil {
		t.Fatal(err)
	}

	combined := `package api

type Combined interface {
	first
	second
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "combined.go"), []byte(combined), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateSymbol(packageDir, "Combined", &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"function Combined:First() end",
		"function Combined:Second() end",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q:\n%s", want, got)
		}
	}
}
