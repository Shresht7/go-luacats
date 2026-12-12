package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateIntegerConstants(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		// MaxRetries limits retry attempts.
		const MaxRetries = 3

		const Mask = 0b101
		const Scale float64 = 1_000
		const First, Second = 0o12, 0x10
		const hidden = 9
		const Future = iota
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- MaxRetries limits retry attempts.
		---@type integer
		MaxRetries = 3

		---@type integer
		Mask = 5

		---@type number
		Scale = 1000

		---@type integer
		First = 10

		---@type integer
		Second = 16

		---@type integer
		Future = 0

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFloatConstants(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		const Pi = 3.14
		const Half = 0x1p-1
		const Scale32 float32 = 16777217
		const Scale64 float64 = 9007199254740993
		const Fraction32 float32 = 0.1
		const TooLarge = 1e1000
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@type number
		Pi = 3.14

		---@type number
		Half = 0.5

		---@type number
		Scale32 = 16777216

		---@type number
		Scale64 = 9007199254740992

		---@type number
		Fraction32 = 0.10000000149011612

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateBooleanConstants(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		const Enabled = true
		const Disabled bool = false
		const hidden = true
		const Alias = Enabled
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@type boolean
		Enabled = true

		---@type boolean
		Disabled = false

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateStringConstants(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "plain",
			source: `const Greeting = "hello"`,
			want:   `Greeting = "hello"`,
		},
		{
			name:   "escaped newline",
			source: `const Greeting = "hello\nworld"`,
			want:   `Greeting = "hello\010world"`,
		},
		{
			name:   "raw string",
			source: "const Greeting = `hello\nworld`",
			want:   `Greeting = "hello\010world"`,
		},
		{
			name:   "quote",
			source: `const Greeting = "say \"hi\""`,
			want:   `Greeting = "say \"hi\""`,
		},
		{
			name:   "byte followed by digit",
			source: `const Bytes = "\xff2"`,
			want:   `Bytes = "\2552"`,
		},
		{
			name:   "unicode",
			source: `const Greeting = "é"`,
			want:   `Greeting = "\195\169"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := strings.NewReader("package example\n" + test.source + "\n")

			var output bytes.Buffer
			if err := Generate("example.go", source, &output); err != nil {
				t.Fatal(err)
			}

			want := "---@meta\n\n---@type string\n" + test.want + "\n\n"
			if got := output.String(); got != want {
				t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestGenerateInheritedConstants(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		const (
			first float32 = 0.1

			// Second keeps its own comment.
			Second
			Third

			A, B = 2, 0x3
			C, D
		)
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		--- Second keeps its own comment.
		---@type number
		Second = 0.10000000149011612

		---@type number
		Third = 0.10000000149011612

		---@type integer
		A = 2

		---@type integer
		B = 3

		---@type integer
		C = 2

		---@type integer
		D = 3

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateIotaConstants(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		const (
			MTInfo = iota
			MTWarning
			MTError
		)

		const (
			_ = iota
			Started
		)

		const (
			A, B = iota, iota
			C, D
		)
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@type integer
		MTInfo = 0

		---@type integer
		MTWarning = 1

		---@type integer
		MTError = 2

		---@type integer
		Started = 1

		---@type integer
		A = 0

		---@type integer
		B = 0

		---@type integer
		C = 1

		---@type integer
		D = 1

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
