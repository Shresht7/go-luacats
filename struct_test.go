package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateStructAnnotations(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		// Point represents a position.
		type Point struct {
			X, Y int
			hidden string
		}
	`))

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- Point represents a position.
		---@class Point
		---@field X integer
		---@field Y integer
		local Point = {}

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFieldAndParameterDescriptions(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		type Point struct {
			// Horizontal coordinate.
			X int
		}

		func Translate(
			// Horizontal distance.
			dx int,
		) {}
	`))

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Point
		---@field X integer Horizontal coordinate.
		local Point = {}

		---@param dx integer Horizontal distance.
		function Translate(dx) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateMultilineFieldAndParameterDescriptions(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Point
		---@field X integer Horizontal coordinate.
		local Point = {}

		---@param dx integer Horizontal distance.
		function Translate(dx) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateInterfacesAndAliases(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package api

		// Status is a state.
		type Status int

		// Notifier sends notifications.
		type Notifier interface {
			Notify(message string) bool
		}
	`))

	var output bytes.Buffer
	if err := Generate("api.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- Status is a state.
		---@alias Status integer

		--- Notifier sends notifications.
		---@class Notifier
		local Notifier = {}

		---@param message string
		---@return boolean
		function Notifier:Notify(message) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGeneratePromotedStructFields(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Outer
		---@field ID integer
		---@field Enabled boolean
		---@field Name boolean
		local Outer = {}

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%swant:\n%s", got, want)
	}
}

func TestGeneratePromotedStructMethods(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	got := output.String()
	for _, want := range []string{
		heredoc(`
			--- Value returns an integer.
			---@return integer
			function Outer:Value() end

		`),
		heredoc(`
			--- Pointer does nothing.
			function Outer:Pointer() end

		`),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("generated output does not contain %q:\n%s", want, got)
		}
	}
}

func TestGenerateEmbeddedInterfaceMethods(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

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

func TestGenerateEmbeddedFieldMethodConflict(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		type innerField struct {
			Run string
		}

		type innerMethod struct{}

		func (innerMethod) Run() {}

		type Outer struct {
			innerField
			innerMethod
		}
	`))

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
	source := strings.NewReader(heredoc(`
		package example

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
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Outer
		---@field ID integer
		---@field Name string
		local Outer = {}

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateNestedPromotedMethods(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		type A struct{}

		func (A) Ping() {}

		type B struct {
			A
		}

		type C struct {
			B
		}
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class A
		local A = {}

		function A:Ping() end

		---@class B
		local B = {}

		function B:Ping() end

		---@class C
		local C = {}

		function C:Ping() end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGeneratePromotedFieldShallowerDepthWins(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Deep
		---@field ID string
		local Deep = {}

		---@class Mid
		---@field ID string
		local Mid = {}

		---@class Shallow
		---@field ID integer
		local Shallow = {}

		---@class Outer
		---@field ID integer
		local Outer = {}

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateAmbiguousPromotedFieldBlocksDeeper(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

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
	source := strings.NewReader(heredoc(`
		package example

		type Node struct {
			*Node
			Value int
		}
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Node
		---@field Value integer
		local Node = {}

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateNestedEmbeddedFieldMethodConflict(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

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
	`))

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
