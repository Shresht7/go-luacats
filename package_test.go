package luacats

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratePackageNamespacesDeclarations(t *testing.T) {
	packageDir := t.TempDir()
	files := map[string]string{
		"api.go": `package api

const Version = "v1"
const DefaultID ID = "default"

func NewClient(id ID) *Client { return nil }
func Register(callback func(Client) ID) {}
`,
		"client.go": `package api

func (c *Client) Close() {}
func (h *hidden) PublicMethod() {}
`,
		"types.go": `package api

type ID string

type hidden struct{}

type Client struct {
	ID ID
}

type Closer interface {
	Close()
}
`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(packageDir, name), []byte(source), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		namespace *string
		want      []string
	}{
		{
			name: "inferred namespace",
			want: []string{
				"---@class api\napi = {}",
				"---@type string\napi.Version = \"v1\"",
				"---@type api.ID\napi.DefaultID = \"default\"",
				"---@param id api.ID",
				"---@return api.Client",
				"function api.NewClient(id) end",
				"---@param callback fun(arg1: api.Client): api.ID",
				"function api.Register(callback) end",
				"---@alias api.ID string",
				"---@class api.Client",
				"---@field ID api.ID",
				"api.Client = {}",
				"function api.Client:Close() end",
				"---@class api.Closer",
				"api.Closer = {}",
				"function api.Closer:Close() end",
			},
		},
		{
			name:      "explicit namespace",
			namespace: stringPointer("custom"),
			want: []string{
				"---@class custom\ncustom = {}",
				"custom.Version = \"v1\"",
				"---@type custom.ID\ncustom.DefaultID = \"default\"",
				"---@param id custom.ID",
				"---@return custom.Client",
				"function custom.NewClient(id) end",
				"---@param callback fun(arg1: custom.Client): custom.ID",
				"function custom.Register(callback) end",
				"---@alias custom.ID string",
				"---@field ID custom.ID",
				"custom.Client = {}",
				"function custom.Client:Close() end",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			if err := GeneratePackage(packageDir, test.namespace, &output); err != nil {
				t.Fatal(err)
			}

			got := output.String()
			if count := strings.Count(got, "---@meta"); count != 1 {
				t.Errorf("got %d meta headers, want 1", count)
			}
			if methodIndex := strings.Index(got, "function "+namespaceName(test.namespace)+".Client:Close() end"); methodIndex >= 0 {
				tableIndex := strings.Index(got, namespaceName(test.namespace)+".Client = {}")
				if tableIndex < 0 || tableIndex > methodIndex {
					t.Errorf("receiver table must be initialized before its method:\n%s", got)
				}
			}
			for _, typeName := range []string{"Client", "Closer"} {
				initialization := namespaceName(test.namespace) + "." + typeName + " ="
				if count := strings.Count(got, initialization); count != 1 {
					t.Errorf("got %d initializations for %s, want 1", count, typeName)
				}
			}
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("generated output does not contain %q:\n%s", want, got)
				}
			}
			if unwanted := "function " + namespaceName(test.namespace) + ".hidden:PublicMethod() end"; strings.Contains(got, unwanted) {
				t.Errorf("generated output contains method on unexported receiver %q:\n%s", unwanted, got)
			}
		})
	}
}

func TestGeneratePackageNamespaceValidation(t *testing.T) {
	packageDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(packageDir, "api.go"), []byte("package api\n"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		namespace string
		wantError string
	}{
		{name: "empty", namespace: "", wantError: "Lua namespace must not be empty"},
		{name: "invalid identifier", namespace: "bad-name", wantError: `invalid lua namespace "bad-name"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			err := GeneratePackage(packageDir, stringPointer(test.namespace), &output)
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want it to contain %q", err, test.wantError)
			}
			if output.Len() != 0 {
				t.Fatalf("wrote output for invalid namespace: %q", output.String())
			}
		})
	}

	t.Run("reserved keyword", func(t *testing.T) {
		var output bytes.Buffer
		if err := GeneratePackage(packageDir, stringPointer("end"), &output); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), "---@class end_\nend_ = {}") {
			t.Fatalf("reserved namespace was not sanitized:\n%s", output.String())
		}
	})
}

func TestGeneratePackageRejectsDirectoryWithoutGoFiles(t *testing.T) {
	var output bytes.Buffer
	err := GeneratePackage(t.TempDir(), nil, &output)
	if err == nil || !strings.Contains(err.Error(), "no Go source files") {
		t.Fatalf("error = %v, want no-source-files error", err)
	}
	if output.Len() != 0 {
		t.Fatalf("wrote output for empty package: %q", output.String())
	}
}

func stringPointer(value string) *string { return &value }

func namespaceName(namespace *string) string {
	if namespace == nil {
		return "api"
	}
	return *namespace
}
