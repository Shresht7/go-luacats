package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateFunctionAnnotations(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		// Adds two values.
		func Add(a, b int) int {
			return a + b
		}

		// Moves the point.
		func (p *Point) Move(dx int) (ok bool) {
			return true
		}

		func hidden() {}
	`))

	var output bytes.Buffer
	if err := Generate("point.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- Adds two values.
		---@param a integer
		---@param b integer
		---@return integer
		function Add(a, b) end

		--- Moves the point.
		---@param dx integer
		---@return boolean ok
		function Point:Move(dx) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateUnnamedParameters(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		// Accepts values without Go parameter names.
		func Consume(int, string) {}
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- Accepts values without Go parameter names.
		---@param arg1 integer
		---@param arg2 string
		function Consume(arg1, arg2) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFunctionTypeAnnotations(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		func Register(callback func(string, *Buffer) error) {}

		func RegisterWithResult(callback func(string) (bool, error)) {}

		func MakePredicate() func (*Buffer) bool {
			return nil
		}
	`))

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
	source := strings.NewReader(heredoc(`
		package example

		func Print(nums ...int) {}

		func Register(callback func(...int) bool) {}
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@param ... integer
		function Print(...) end

		---@param callback fun(...: integer): boolean
		function Register(callback) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
