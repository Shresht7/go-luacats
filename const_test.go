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
		"---@type integer\nSecond = 16\n\n"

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
