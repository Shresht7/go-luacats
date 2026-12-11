package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateIntegerConstants(t *testing.T) {
	source := strings.NewReader(`package example

// MaxRetries limits retry attempts.
const MaxRetries = 3

const Mask = 0b101
const Scale float64 = 1_000
const First, Second = 0o12, 0x10
const hidden = 9
const Future = iota
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- MaxRetries limits retry attempts.\n" +
		"---@type integer\nMaxRetries = 3\n\n" +
		"---@type integer\nMask = 5\n\n" +
		"---@type number\nScale = 1000\n\n" +
		"---@type integer\nFirst = 10\n\n" +
		"---@type integer\nSecond = 16\n\n" +
		"---@type integer\nFuture = 0\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateFloatConstants(t *testing.T) {
	source := strings.NewReader(`package example

const Pi = 3.14
const Half = 0x1p-1
const Scale32 float32 = 16777217
const Scale64 float64 = 9007199254740993
const Fraction32 float32 = 0.1
const TooLarge = 1e1000
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@type number\nPi = 3.14\n\n" +
		"---@type number\nHalf = 0.5\n\n" +
		"---@type number\nScale32 = 16777216\n\n" +
		"---@type number\nScale64 = 9007199254740992\n\n" +
		"---@type number\nFraction32 = 0.10000000149011612\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateBooleanConstants(t *testing.T) {
	source := strings.NewReader(`package example

const Enabled = true
const Disabled bool = false
const hidden = true
const Alias = Enabled
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@type boolean\nEnabled = true\n\n" +
		"---@type boolean\nDisabled = false\n\n"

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
	source := strings.NewReader(`package example

const (
	first float32 = 0.1

	// Second keeps its own comment.
	Second
	Third

	A, B = 2, 0x3
	C, D
)
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- Second keeps its own comment.\n" +
		"---@type number\nSecond = 0.10000000149011612\n\n" +
		"---@type number\nThird = 0.10000000149011612\n\n" +
		"---@type integer\nA = 2\n\n" +
		"---@type integer\nB = 3\n\n" +
		"---@type integer\nC = 2\n\n" +
		"---@type integer\nD = 3\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}

func TestGenerateIotaConstants(t *testing.T) {
	source := strings.NewReader(`package example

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
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"---@type integer\nMTInfo = 0\n\n" +
		"---@type integer\nMTWarning = 1\n\n" +
		"---@type integer\nMTError = 2\n\n" +
		"---@type integer\nStarted = 1\n\n" +
		"---@type integer\nA = 0\n\n" +
		"---@type integer\nB = 0\n\n" +
		"---@type integer\nC = 1\n\n" +
		"---@type integer\nD = 1\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
