package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "example.go")
	target := filepath.Join(dir, "example.lua")

	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := run([]string{source, target}, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	got := stdout.String()
	want := "Generated LuaCATS\n"
	if got != want {
		t.Errorf("stdout: got %q, want %q", got, want)
	}

	file, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(file) != "---@meta\n\n" {
		t.Fatalf("target: got %q", file)
	}
}

func TestRunRequiresSource(t *testing.T) {
	var stdout bytes.Buffer
	if err := run(nil, nil, &stdout); err == nil {
		t.Fatal("expected an error for missing source")
	}
}

func TestRunWritesFileToStdoutByDefault(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "example.go")
	target := filepath.Join(dir, "example.lua")

	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := run([]string{source}, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	got := stdout.String()
	want := "---@meta\n\n"
	if got != want {
		t.Errorf("stdout: got %q, want %q", got, want)
	}

	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no output file, got stat error: %v", err)
	}
}

func TestRunWritersDirectoryToStdoutByDefault(t *testing.T) {
	source := t.TempDir()

	inputs := map[string]string{
		"a.go": "package example\ntype Alpha struct{}\n",
		"b.go": "package example\ntype Beta struct{}\n",
	}

	for name, content := range inputs {
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var stdout bytes.Buffer
	if err := run([]string{source}, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Alpha
		local Alpha = {}

		---@class Beta
		local Beta = {}

	`)

	if got := stdout.String(); got != want {
		t.Errorf("stdout: got %q, want %q", got, want)
	}

	for _, name := range []string{"a.lua", "b.lua"} {
		if _, err := os.Stat(filepath.Join(source, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected no %s output file, got stat error: %v", name, err)
		}
	}
}

func TestRunRejectsEmptyTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "example.go")
	target := filepath.Join(dir, "example.lua")
	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("existing output"), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := run([]string{source, ""}, nil, &stdout); err == nil {
		t.Error("expected an error for an empty target")
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "existing output" {
		t.Fatalf("target changed: %q", got)
	}
}

func TestRunHelpAndVersion(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "short help",
			args: []string{"-h"},
			want: "go-luacats <source> [target]",
		},
		{
			name: "long help",
			args: []string{"--help"},
			want: "go-luacats <package-dir> [target.lua] --package [--namespace name]",
		},
		{
			name: "short version",
			args: []string{"-v"},
			want: "go-luacats " + version,
		},
		{
			name: "long version",
			args: []string{"--version"},
			want: "go-luacats " + version,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			if err := run(test.args, nil, &stdout); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(stdout.String(), test.want) {
				t.Fatalf("output %q does not contain %q", stdout.String(), test.want)
			}
		})
	}
}

func TestRunWithDirectoryTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	target := filepath.Join(dir, "generated")

	if err := os.Mkdir(source, 0755); err != nil {
		t.Fatal(err)
	}

	inputs := map[string]string{
		"first.go":  "package example\ntype First struct{}\n",
		"second.go": "package example\ntype Second struct{}\n",
	}
	for name, content := range inputs {
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var stdout bytes.Buffer
	if err := run([]string{source, target}, nil, &stdout); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "Generated LuaCATS\n"; got != want {
		t.Fatalf("stdout: got %q, want %q", got, want)
	}

	want := map[string]string{
		"first.lua":  "---@meta\n\n---@class First\nlocal First = {}\n\n",
		"second.lua": "---@meta\n\n---@class Second\nlocal Second = {}\n\n",
	}
	for name, expected := range want {
		got, err := os.ReadFile(filepath.Join(target, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != expected {
			t.Errorf("%s: got %q, want %q", name, got, expected)
		}
	}
}

func TestRunWithSelectedTypes(t *testing.T) {
	root := t.TempDir()
	pointDir := filepath.Join(root, "internal", "api")
	widgetDir := filepath.Join(root, "internal", "ui")
	target := filepath.Join(t.TempDir(), "generated")

	for _, dir := range []string{pointDir, widgetDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	pointSource := "package api\ntype Point struct { X int }\n"
	if err := os.WriteFile(filepath.Join(pointDir, "point.go"), []byte(pointSource), 0644); err != nil {
		t.Fatal(err)
	}

	widgetSource := "package ui\ntype Widget struct { Name string }\n"
	if err := os.WriteFile(filepath.Join(widgetDir, "widget.go"), []byte(widgetSource), 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{
		"--symbol", "internal/api.Point",
		root, target,
		"--symbol", "internal/ui.Widget",
	}
	var stdout bytes.Buffer
	if err := run(args, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	wantFiles := map[string]string{
		filepath.Join("internal", "api", "Point.lua"): "---@meta\n\n---@class Point\n---@field X integer\nlocal Point = {}\n\n",
		filepath.Join("internal", "ui", "Widget.lua"): "---@meta\n\n---@class Widget\n---@field Name string\nlocal Widget = {}\n\n",
	}
	for relPath, want := range wantFiles {
		got, err := os.ReadFile(filepath.Join(target, relPath))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s: got %q, want %q", relPath, got, want)
		}
	}

}

func TestRunReadsStdinToStdout(t *testing.T) {
	source := strings.NewReader("package example\ntype Point struct { X int }\n")

	var stdout bytes.Buffer
	if err := run([]string{"-"}, source, &stdout); err != nil {
		t.Fatal(err)
	}

	want := "---@meta\n\n---@class Point\n---@field X integer\nlocal Point = {}\n\n"
	if got := stdout.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunReadsStdinToFile(t *testing.T) {
	target := filepath.Join(t.TempDir(), "out.lua")
	source := strings.NewReader("package example\ntype Point struct { X int }\n")

	var stdout bytes.Buffer
	if err := run([]string{"-", target}, source, &stdout); err != nil {
		t.Fatal(err)
	}

	got, err_ := os.ReadFile(target)
	if err_ != nil {
		t.Fatal(err_)
	}

	if string(got) != "---@meta\n\n---@class Point\n---@field X integer\nlocal Point = {}\n\n" {
		t.Error("unexpected output")
	}
}

func TestRunStdinToFilePreservesTargetOnParseError(t *testing.T) {
	target := filepath.Join(t.TempDir(), "out.lua")
	if err := os.WriteFile(target, []byte("existing output"), 0644); err != nil {
		t.Fatal(err)
	}

	source := strings.NewReader("package example\ntype Broken struct {\n")
	var stdout bytes.Buffer
	if err := run([]string{"-", target}, source, &stdout); err == nil {
		t.Fatal("expected a parse error")
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "existing output" {
		t.Fatalf("target changed: %q", got)
	}
}

func TestRunWithSelectedMethodAndFunction(t *testing.T) {
	root := t.TempDir()
	packageDir := filepath.Join(root, "internal", "api")
	target := filepath.Join(t.TempDir(), "generated")

	if err := os.MkdirAll(packageDir, 0755); err != nil {
		t.Fatal(err)
	}

	source := `package api

type Widget struct{}

func (w *Widget) Save(path string) error {
	return nil
}

func (w *Widget) Reset() {}

func Double(x int) int {
	return x * 2
}
`
	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{
		root, target,
		"--symbol", "internal/api.Widget:Save",
		"--symbol", "internal/api.Double",
	}
	var stdout bytes.Buffer
	if err := run(args, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	wantFiles := map[string]string{
		"Widget.Save.lua": "---@meta\n\n---@param path string\n---@return any\nfunction Widget:Save(path) end\n\n",
		"Double.lua":      "---@meta\n\n---@param x integer\n---@return integer\nfunction Double(x) end\n\n",
	}
	for name, want := range wantFiles {
		path := filepath.Join(target, "internal", "api", name)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestParseArgsRejectsUnknownOption(t *testing.T) {
	_, err := parseArgs([]string{"source", "target", "--unknown"})
	if err == nil {
		t.Fatal("expected an error for an unknown object")
	}
}

func TestRunWithSelectedTypesToStdout(t *testing.T) {
	root := t.TempDir()
	packageDir := filepath.Join(root, "internal", "api")
	if err := os.MkdirAll(packageDir, 0755); err != nil {
		t.Fatal(err)
	}

	source := heredoc(`
		package api

		type Point struct { X int }

		func Double(x int) int {
			return x * 2
		}
	`)

	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	args := []string{
		root,
		"--symbol", "internal/api.Point",
		"--symbol", "internal/api.Double",
	}

	var stdout bytes.Buffer
	if err := run(args, nil, &stdout); err != nil {
		t.Fatal(err)
	}

	want := heredoc(`
		---@meta

		---@class Point
		---@field X integer
		local Point = {}

		---@param x integer
		---@return integer
		function Double(x) end

	`)

	if got := stdout.String(); got != want {
		t.Errorf("stdout got %q, want %q", got, want)
	}
}

func TestRunWithPackageMode(t *testing.T) {
	packageDir := t.TempDir()
	source := `package api

type Client struct { ID int }

func (c *Client) Close() {}

func NewClient(id int) *Client { return nil }
`
	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("stdout with inferred namespace", func(t *testing.T) {
		var stdout bytes.Buffer
		if err := run([]string{packageDir, "--package"}, nil, &stdout); err != nil {
			t.Fatal(err)
		}

		got := stdout.String()
		for _, want := range []string{
			"---@class api\napi = {}",
			"---@class api.Client",
			"function api.Client:Close() end",
			"function api.NewClient(id) end",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("stdout does not contain %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, "Generated LuaCATS") {
			t.Errorf("stdout contains a status message: %q", got)
		}
	})

	t.Run("file with namespace override", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "api.lua")
		var stdout bytes.Buffer
		args := []string{packageDir, target, "--package", "--namespace", "custom"}
		if err := run(args, nil, &stdout); err != nil {
			t.Fatal(err)
		}
		if got, want := stdout.String(), "Generated LuaCATS\n"; got != want {
			t.Fatalf("stdout: got %q, want %q", got, want)
		}

		generated, err := os.ReadFile(target)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"---@class custom\ncustom = {}",
			"---@class custom.Client",
			"function custom.Client:Close() end",
			"function custom.NewClient(id) end",
		} {
			if !strings.Contains(string(generated), want) {
				t.Errorf("generated file does not contain %q:\n%s", want, generated)
			}
		}
	})

	t.Run("file target must have lua extension", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "api.txt")
		var stdout bytes.Buffer
		err := run([]string{packageDir, target, "--package"}, nil, &stdout)
		if err == nil || !strings.Contains(err.Error(), "target must be a .lua file") {
			t.Fatalf("error = %v, want invalid-target-extension error", err)
		}
	})
}

func TestParseArgsPackageOptions(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantError string
	}{
		{
			name:      "namespace requires package mode",
			args:      []string{"source", "--namespace", "api"},
			wantError: "--namespace requires --package",
		},
		{
			name:      "package and symbol are exclusive",
			args:      []string{"source", "--package", "--symbol", "pkg.Type"},
			wantError: "--package cannot be combined with --symbol",
		},
		{
			name:      "namespace value is required",
			args:      []string{"source", "--package", "--namespace="},
			wantError: "requires a namespace name",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseArgs(test.args); err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want it to contain %q", err, test.wantError)
			}
		})
	}
}
