package luacats

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	source := strings.NewReader(`package example

type Point struct {
	X int
	Y int
}
`)

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Point\n" +
		"---@field X integer\n" +
		"---@field Y integer\n" +
		"local Point = {}\n\n"

	if output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
}

// Writer that always fails
type failingWriter struct {
	err error
}

// Implements io.Writer but always fails
func (w failingWriter) Write(_ []byte) (int, error) {
	return 0, w.err
}

func TestGenerateReturnsWriteError(t *testing.T) {
	source := strings.NewReader("package example\n")
	writeErr := errors.New("write failed")
	err := Generate("example.go", source, failingWriter{err: writeErr})
	if !errors.Is(err, writeErr) {
		t.Fatalf("got error %v, want %v", err, writeErr)
	}
}

func TestGenerateDoesNotWriteOnParseError(t *testing.T) {
	source := strings.NewReader("package example\ntype Broken struct{\n")
	var output bytes.Buffer
	if err := Generate("broken.go", source, &output); err == nil {
		t.Fatal("expected parse error, got nil")
	}
	if output.Len() != 0 {
		t.Fatalf("output should be empty: %q", output.String())
	}
}

func TestGenerateFile(t *testing.T) {
	source := filepath.Join(t.TempDir(), "example.go")
	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := GenerateFromFile(source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	want := "---@meta\n\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGenerateFileReturnsOpenError(t *testing.T) {
	source := filepath.Join(t.TempDir(), "missing.go")

	err := GenerateFromFile(source, &bytes.Buffer{})
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestGenerateFileFromFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "example.go")
	target := filepath.Join(dir, "example.lua")
	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old output"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := GenerateFileFromFile(source, target); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "---@meta\n\n" {
		t.Fatalf("got %q, want LuaCATS output", string(got))
	}

}

func TestGenerateFileFromFilePreservesTargetOnParseError(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "bad.go")
	target := filepath.Join(dir, "bad.lua")
	if err := os.WriteFile(source, []byte("package example\ntype Broken struct {\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("existing output"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := GenerateFileFromFile(source, target); err == nil {
		t.Fatal("expected a parse error")
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "existing output" {
		t.Fatalf("target changed: %q", string(got))
	}
}

func TestGenerateFileFromFileRejectsSourceAsTarget(t *testing.T) {
	source := filepath.Join(t.TempDir(), "example.go")
	original := "package example\n"

	if err := os.WriteFile(source, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}

	if err := GenerateFileFromFile(source, source); err == nil {
		t.Fatal("expected an error for identical source and target")
	}

	got, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != original {
		t.Fatalf("soruce changed: %q", string(got))
	}
}

func TestGenerateFileFromFileRejectsHardLink(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "example.go")
	target := filepath.Join(dir, "linked.lua")
	original := "package example\n"

	if err := os.WriteFile(source, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, target); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}

	if err := GenerateFileFromFile(source, target); err == nil {
		t.Fatal("expected an error for a target linked to the source")
	}

	got, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Fatalf("source changed: %q", got)
	}
}

func TestGenerateStructAnnotations(t *testing.T) {
	source := strings.NewReader(`package example

// Point represents a position.
type Point struct {
	X, Y int
	hidden string
}
`)

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Point represents a position.\n" +
		"---@class Point\n" +
		"---@field X integer\n" +
		"---@field Y integer\n" +
		"local Point = {}\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFunctionAnnotations(t *testing.T) {
	source := strings.NewReader(`package example

// Adds two values.
func Add(a, b int) int {
	return a + b
}

// Moves the point.
func (p *Point) Move(dx int) (ok bool) {
	return true
}

func hidden() {}
`)

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Adds two values.\n" +
		"---@param a integer\n" +
		"---@param b integer\n" +
		"---@return integer\n" +
		"function Add(a, b) end\n\n" +
		"--- Moves the point.\n" +
		"---@param dx integer\n" +
		"---@return boolean ok\n" +
		"function Point:Move(dx) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateUnnamedParameters(t *testing.T) {
	source := strings.NewReader(`package example

// Accepts values without Go parameter names.
func Consume(int, string) {}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Accepts values without Go parameter names.\n" +
		"---@param arg1 integer\n" +
		"---@param arg2 string\n" +
		"function Consume(arg1, arg2) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFieldAndParameterDescriptions(t *testing.T) {
	source := strings.NewReader(`package example

type Point struct {
	// Horizontal coordinate.
	X int
}

func Translate(
	// Horizontal distance.
	dx int,
) {}
`)

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Point\n" +
		"---@field X integer Horizontal coordinate.\n" +
		"local Point = {}\n\n" +
		"---@param dx integer Horizontal distance.\n" +
		"function Translate(dx) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateMultilineFieldAndParameterDescriptions(t *testing.T) {
	source := strings.NewReader(`package example

type Point struct {
	// Horizontal
	// coordinate.
	X int
}

func Translate(
	// Horizontal
	// distance.
	dx int,
) {}
`)

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Point\n" +
		"---@field X integer Horizontal coordinate.\n" +
		"local Point = {}\n\n" +
		"---@param dx integer Horizontal distance.\n" +
		"function Translate(dx) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateInterfacesAndAliases(t *testing.T) {
	source := strings.NewReader(`package api

// Status is a state.
type Status int

// Notifier sends notifications.
type Notifier interface {
	Notify(message string) bool
}
`)

	var output bytes.Buffer
	if err := Generate("api.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Status is a state.\n" +
		"---@alias Status integer\n\n" +
		"--- Notifier sends notifications.\n" +
		"---@class Notifier\n" +
		"local Notifier = {}\n\n" +
		"---@param message string\n" +
		"---@return boolean\n" +
		"function Notifier:Notify(message) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGeneratePromotedStructFields(t *testing.T) {
	source := strings.NewReader(`package example
	
type inner struct {
	ID 		int
	Name 	string
}

type pointerInner struct {
	Enabled bool
}

type left struct {
	Clash int
}

type right struct {
	Clash string
}

type Outer struct {
	inner
	*pointerInner
	Name bool
	left
	right
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Outer\n" +
		"---@field ID integer\n" +
		"---@field Enabled boolean\n" +
		"---@field Name boolean\n" +
		"local Outer = {}\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%swant:\n%s", got, want)
	}
}

func TestGeneratePromotedStructMethods(t *testing.T) {
	source := strings.NewReader(`package example

type inner struct{}

// Value returns an integer.
func (inner) Value() int {
	return 0
}

// Pointer does nothing.
func (*inner) Pointer() {}

type Outer struct {
	inner
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"--- Value returns an integer.\n---@return integer\nfunction Outer:Value() end\n\n",
		"--- Pointer does nothing.\nfunction Outer:Pointer() end\n\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q:\n%s", want, got)
		}
	}
}

func TestGenerateEmbeddedInterfaceMethods(t *testing.T) {
	source := strings.NewReader(`package example

type first interface {
	First() int
	Shared()
}

type second interface {
	Second() string
	Shared()
}

type Combined interface {
	first
	second
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"function Combined:First() end",
		"function Combined:Second() end",
		"function Combined:Shared() end",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q:\n%s", want, got)
		}
	}

	if count := strings.Count(got, "function Combined:Shared() end"); count != 1 {
		t.Errorf("got %d Combined:Shared definitions, want 1", count)
	}
}

func TestGenerateFunctionTypeAnnotations(t *testing.T) {
	source := strings.NewReader(`package example
	
func Register(callback func(string, *Buffer) error) {}

func RegisterWithResult(callback func(string) (bool, error)) {}

func MakePredicate() func (*Buffer) bool {
	return nil
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		"---@param callback fun(arg1: string, arg2: Buffer): any",
		"---@param callback fun(arg1: string):(boolean, any)",
		"---@return fun(arg1: Buffer): boolean",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q", want)
		}
	}
}

func TestGenerateVariadicAndCallbackFunctionTypes(t *testing.T) {
	source := strings.NewReader(`package example
	
func Print(nums ...int) {}

func Register(callback func(...int) bool) {}	
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@param ... integer\n" +
		"function Print(...) end\n\n" +
		"---@param callback fun(...: integer): boolean\n" +
		"function Register(callback) end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateEmbeddedFieldMethodConflict(t *testing.T) {
	source := strings.NewReader(`package example

type innerField struct {
	Run string
}

type innerMethod struct{}

func (innerMethod) Run() {}

type Outer struct {
	innerField
	innerMethod
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	if strings.Contains(got, "---@field Run") {
		t.Errorf("ambiguous promoted field was generated:\n%s", got)
	}
	if strings.Contains(got, "function Outer:Run() end") {
		t.Errorf("ambiguous promoted method was generated:\n%s", got)
	}
}

func TestGenerateNestedPromotedStructFields(t *testing.T) {
	source := strings.NewReader(`package example

type inner struct {
	ID int
}

type middle struct {
	inner
}

type Outer struct {
	middle
	Name string
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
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

func TestGenerateNestedPromotedMethods(t *testing.T) {
	source := strings.NewReader(`package example

type A struct{}

func (A) Ping() {}

type B struct {
	A
}

type C struct {
	B
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class A\n" +
		"local A = {}\n\n" +
		"function A:Ping() end\n\n" +
		"---@class B\n" +
		"local B = {}\n\n" +
		"function B:Ping() end\n\n" +
		"---@class C\n" +
		"local C = {}\n\n" +
		"function C:Ping() end\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGeneratePromotedFieldShallowerDepthWins(t *testing.T) {
	source := strings.NewReader(`package example

type Deep struct {
	ID string
}

type Mid struct {
	Deep
}

type Shallow struct {
	ID int
}

type Outer struct {
	Mid
	Shallow
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Deep\n" +
		"---@field ID string\n" +
		"local Deep = {}\n\n" +
		"---@class Mid\n" +
		"---@field ID string\n" +
		"local Mid = {}\n\n" +
		"---@class Shallow\n" +
		"---@field ID integer\n" +
		"local Shallow = {}\n\n" +
		"---@class Outer\n" +
		"---@field ID integer\n" +
		"local Outer = {}\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateAmbiguousPromotedFieldBlocksDeeper(t *testing.T) {
	source := strings.NewReader(`package example

type Deep struct {
	ID int
}

type Mid struct {
	Deep
}

type Left struct {
	ID int
}

type Right struct {
	ID int
}

type Outer struct {
	Mid
	Left
	Right
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	// Ambiguity at depth 1 (Left/Right) must block the deeper Mid->Deep ID.
	if strings.Contains(got, "---@class Outer\n---@field ID") {
		t.Fatalf("ambiguous promoted field should be blocked:\n%s", got)
	}
}

func TestGenerateEmbeddedCycleIsSafe(t *testing.T) {
	source := strings.NewReader(`package example

type Node struct {
	*Node
	Value int
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@class Node\n" +
		"---@field Value integer\n" +
		"local Node = {}\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateNestedEmbeddedFieldMethodConflict(t *testing.T) {
	source := strings.NewReader(`package example

type A struct {
	Run int
}

type B struct{}

func (B) Run() {}

type MidA struct {
	A
}

type MidB struct {
	B
}

type Outer struct {
	MidA
	MidB
}
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	// Cross-kind conflict at the same (nested) depth: neither should be promoted.
	if strings.Contains(got, "---@class Outer\n---@field Run") {
		t.Fatalf("conflicting promoted field was generated on Outer:\n%s", got)
	}
	if strings.Contains(got, "function Outer:Run() end") {
		t.Fatalf("conflicting promoted method was generated on Outer:\n%s", got)
	}
	// Sanity: the source field/method still exist on their original types.
	if !strings.Contains(got, "---@class A\n---@field Run integer") {
		t.Fatalf("expected original field on A:\n%s", got)
	}
	if !strings.Contains(got, "function B:Run() end") {
		t.Fatalf("expected original method on B:\n%s", got)
	}
}
