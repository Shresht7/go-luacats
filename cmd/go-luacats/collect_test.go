package main

import (
	"go/build"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCollectGoFilesFromFile(t *testing.T) {
	source := filepath.Join(t.TempDir(), "example.go")
	if err := os.WriteFile(source, []byte("package example\n"), 0644); err != nil {
		t.Fatal(err)
	}

	files, isDir, err := collectGoFiles(source)
	if err != nil {
		t.Fatal(err)
	}

	if isDir {
		t.Fatal("isDir = true, want false")
	}

	if want := []string{source}; !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %v, want %v", files, want)
	}
}

func TestCollectGoFilesFromDirectory(t *testing.T) {
	source := t.TempDir()
	nested := filepath.Join(source, "nested")
	if err := os.Mkdir(nested, 0755); err != nil {
		t.Fatal(err)
	}

	for name, content := range map[string]string{
		"a.go":                               "package example\n",
		"z.go":                               "package example\n",
		"notes.txt":                          "not Go source",
		filepath.Join("nested", "nested.go"): "package example\n",
	} {
		path := filepath.Join(source, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	files, isDir, err := collectGoFiles(source)
	if err != nil {
		t.Fatal(err)
	}

	if !isDir {
		t.Fatal("isDir = false, want true")
	}

	want := []string{
		filepath.Join(source, "a.go"),
		filepath.Join(source, "z.go"),
	}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %v, want %v", files, want)
	}
}

func TestCollectGoFilesMissingSource(t *testing.T) {
	source := filepath.Join(t.TempDir(), "missing.go")

	files, isDir, err := collectGoFiles(source)
	if err == nil {
		t.Fatal("expected an error for missing source")
	}

	if files != nil {
		t.Fatalf("files should be nil, got %v", files)
	}

	if isDir {
		t.Fatal("isDir = true, want false")
	}
}

func TestCollectGoFilesRespectsBuildConstraints(t *testing.T) {
	source := t.TempDir()

	files := map[string]string{
		"active.go":       "//go:build " + build.Default.GOOS + "\n\npackage example\n",
		"inactive.go":     "//go:build !" + build.Default.GOOS + "\n\npackage example\n",
		"example_test.go": "package example\n",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	got, isDir, err := collectGoFiles(source)
	if err != nil {
		t.Fatal(err)
	}

	if !isDir {
		t.Fatal("isDir = false, want true")
	}

	want := []string{filepath.Join(source, "active.go")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
}

func TestCollectGoFilesKeepExplicitFiles(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"example_test.go": "package example\n",
		"inactive.go":     "//go:build !" + build.Default.GOOS + "\n\npackage example\n",
	}

	for name, content := range files {
		t.Run(name, func(t *testing.T) {
			source := filepath.Join(dir, name)
			if err := os.WriteFile(source, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}

			got, isDir, err := collectGoFiles(source)
			if err != nil {
				t.Fatal(err)
			}

			if isDir {
				t.Fatal("isDir = true, want false")
			}

			want := []string{source}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("files = %v, want %v", got, want)
			}
		})
	}
}
