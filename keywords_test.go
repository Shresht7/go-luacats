package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestLuaParameterNameReservedKeywords(t *testing.T) {
	keywords := []string{
		"and", "break", "do", "else", "elseif", "end", "false", "for",
		"function", "goto", "if", "in", "local", "nil", "not", "or",
		"repeat", "return", "then", "true", "until", "while",
	}

	for _, keyword := range keywords {
		t.Run(keyword, func(t *testing.T) {
			if got, want := luaParameterName(keyword, make(map[string]any)), keyword+"_"; got != want {
				t.Errorf("luaParameterName(%q) = %q, want %q", keyword, got, want)
			}
		})
	}
}

func TestGenerateReservedParameterNames(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		func Consume(end, end_ int) {}

		func Register(callback func(end int)) {}
	`))

	var output bytes.Buffer
	if err := Generate("example.go", source, &output); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@param end_ integer
		---@param end__2 integer
		function Consume(end_, end__2) end

		---@param callback fun(end_: integer)
		function Register(callback) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
