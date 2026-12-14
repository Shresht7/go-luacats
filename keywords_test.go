package luacats

import (
	"bytes"
	"strings"
	"testing"
)

func TestLuaIdentifierNameReservedKeywords(t *testing.T) {
	keywords := []string{
		"and", "break", "do", "else", "elseif", "end", "false", "for",
		"function", "goto", "if", "in", "local", "nil", "not", "or",
		"repeat", "return", "then", "true", "until", "while",
	}

	for _, keyword := range keywords {
		t.Run(keyword, func(t *testing.T) {
			if got, want := luaIdentifierName(keyword, make(map[string]struct{})), keyword+"_"; got != want {
				t.Errorf("luaIdentifierName(%q) = %q, want %q", keyword, got, want)
			}
		})
	}
}

func TestGenerateReservedIdentifiers(t *testing.T) {
	source := strings.NewReader(heredoc(`
		package example

		func Consume(end, end_ int) {}
		func Returns() (end int) { return }

		func Register(callback func(end int)) {}
		func RegisterResult(callback func() (end int)) {}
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

		---@return integer end_
		function Returns() end

		---@param callback fun(end_: integer)
		function Register(callback) end

		---@param callback fun(): end_: integer
		function RegisterResult(callback) end

	`)

	if got := output.String(); got != want {
		t.Fatalf("generated output:\n%s\nwant:\n%s", got, want)
	}
}
