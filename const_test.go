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
