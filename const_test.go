package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateSimpleIntegerConstant(t *testing.T) {
	source := strings.NewReader(`package example

// MaxRetries limits retry attempts.
const MaxRetries = 3

const hidden = 1
`)

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n" +
		"--- MaxRetries limits retry attempts.\n" +
		"---@type integer\n" +
		"MaxRetries = 3\n\n"

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
