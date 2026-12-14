package luacats

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"os"
)

// GeneratePackage writes LuaCATS definitions for eligible Go files in packageDir,
// namespaced under a public Lua table. packageDir must be a filesystem path to a
// package directory. If namespace is nil, the Go package name is used; otherwise,
// namespace selects the table name.
func GeneratePackage(packageDir string, namespace *string, dst io.Writer) error {

	info, err := os.Stat(packageDir)
	if err != nil {
		return fmt.Errorf("stat package directory %s: %w", packageDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a package directory", packageDir)
	}

	entries, err := os.ReadDir(packageDir)
	if err != nil {
		return fmt.Errorf("read package directory %s: %w", packageDir, err)
	}

	var packageName string
	var decls []ast.Decl
	if err = parsePackageFiles(packageDir, entries, func(file *ast.File) error {
		packageName = file.Name.Name
		decls = append(decls, file.Decls...)
		return nil
	}); err != nil {
		return err
	}

	if packageName == "" {
		return fmt.Errorf("no Go source files in package directory %s", packageDir)
	}

	name := packageName
	if namespace != nil {
		name = *namespace
	}
	name, err = normalizeLuaNamespace(name)
	if err != nil {
		return err
	}

	packageDecls := filterUnexportedReceiverMethods(decls)
	return newRenderer(decls, name, dst).processDecls(packageDecls)
}

// filterUnexportedReceiverMethods keeps package-level output focused on the
// exported API by omitting methods whose receiver type is not exported. The
// original declarations remain available as renderer context for promoted methods.
func filterUnexportedReceiverMethods(decls []ast.Decl) []ast.Decl {
	exportedTypes := make(map[string]bool)
	for _, decl := range decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if ok && typeSpec.Name.IsExported() {
				exportedTypes[typeSpec.Name.Name] = true
			}
		}
	}

	filtered := make([]ast.Decl, 0, len(decls))
	for _, decl := range decls {
		method, ok := decl.(*ast.FuncDecl)
		if ok && method.Recv != nil && !exportedTypes[receiverTypeName(method)] {
			continue
		}
		filtered = append(filtered, decl)
	}
	return filtered
}

// normalizeLuaNamespace ensures the name is valid for Lua.
func normalizeLuaNamespace(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("Lua namespace must not be empty")
	}

	if _, reserved := luaKeywords[name]; reserved {
		name += "_"
	}

	if !isLuaIdentifier(name) {
		return "", fmt.Errorf("invalid lua namespace %q", name)
	}

	return name, nil
}

// isLuaIdentifier checks if name is a valid Lua identifier (letters, digits, _).
func isLuaIdentifier(name string) bool {
	if name == "" {
		return false
	}

	for i, r := range name {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r == '_' || i > 0 && r >= '0' && r <= '9') {
			continue
		}
		return false
	}

	return true
}
