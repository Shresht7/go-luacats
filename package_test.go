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
`,
		"types.go": `package api

type ID string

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
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("generated output does not contain %q:\n%s", want, got)
				}
			}
		})
	}
}

func stringPointer(value string) *string { return &value }

func namespaceName(namespace *string) string {
	if namespace == nil {
		return "api"
	}
	return *namespace
}
