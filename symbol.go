package luacats

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// GenerateSymbol writes LuaCATS definitions for an exported symbol in packageDir.
// symbolName may be a type, function, or constant name, or a method selector such as "Widget.Save".
// When selecting a type, its exported methods are also included.
// GenerateSymbol does not close dst.
func GenerateSymbol(packageDir, symbolName string, dst io.Writer) error {

	// Check package directory exists and is a directory
	info, err := os.Stat(packageDir)
	if err != nil {
		return fmt.Errorf("stat package directory %s: %w", packageDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a package directory", packageDir)
	}

	// Read all Go files in the package
	entries, err := os.ReadDir(packageDir)
	if err != nil {
		return fmt.Errorf("read package directory %s: %w", packageDir, err)
	}

	// Create a new symbol selection
	selection, err := newSymbolSelection(symbolName)
	if err != nil {
		return err
	}

	// Parse package files, collect their types and methods, and add declarations to the selection.
	structs := make(map[string]*ast.StructType)
	methods := make(map[string][]*ast.FuncDecl)
	if err := parsePackageFiles(packageDir, entries, func(file *ast.File) error {
		for name, structType := range collectStructTypes(file.Decls) {
			structs[name] = structType
		}
		for receiver, receiverMethods := range collectMethods(file.Decls) {
			methods[receiver] = append(methods[receiver], receiverMethods...)
		}
		return selection.addFile(file, packageDir)
	}); err != nil {
		return err
	}

	// Get all relevant decls from selection
	decls, err := selection.declarations(packageDir)
	if err != nil {
		return err
	}

	// Generate LuaCATS output directly to the destination
	if err := processDeclsWithContext(decls, structs, methods, dst); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}
	return nil
}

type symbolSelection struct {
	symbolName   string
	receiverName string
	methodName   string
	isMethod     bool
	declaration  ast.Decl
	methods      []*ast.FuncDecl
}

func newSymbolSelection(symbolName string) (*symbolSelection, error) {
	receiverName, methodName, isMethod := strings.Cut(symbolName, ".")
	if isMethod && (receiverName == "" || methodName == "" || strings.Contains(methodName, ".")) {
		return nil, fmt.Errorf("invalid method selector %q", symbolName)
	}

	return &symbolSelection{
		symbolName:   symbolName,
		receiverName: receiverName,
		methodName:   methodName,
		isMethod:     isMethod,
	}, nil
}

func (s *symbolSelection) addFile(file *ast.File, packageDir string) error {
	// Collect type and methods
	for _, decl := range file.Decls {
		switch d := decl.(type) {

		// Handle type and constant declarations
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE:
				for _, spec := range d.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)

					// Skip if not the type we're looking for
					if !ok || typeSpec.Name.Name != s.symbolName {
						continue
					}

					// Must be exported
					if !typeSpec.Name.IsExported() {
						return fmt.Errorf("type %s is not exported", s.symbolName)
					}

					// Must not be declared twice
					if s.declaration != nil {
						return fmt.Errorf("type %s is declared more than once in %s", s.symbolName, packageDir)
					}

					// Save the selected declaration
					s.declaration = &ast.GenDecl{
						Doc:   d.Doc,
						Tok:   d.Tok,
						Specs: []ast.Spec{typeSpec},
					}
				}

			case token.CONST:
				if err := s.addConstDecl(d, packageDir); err != nil {
					return err
				}
			}

		case *ast.FuncDecl:
			// Handle method selector
			if s.isMethod {
				if d.Recv != nil && receiverTypeName(d) == s.receiverName && d.Name.Name == s.methodName {
					if !d.Name.IsExported() {
						return fmt.Errorf("method %s is not exported", s.symbolName)
					}
					if s.declaration != nil {
						return fmt.Errorf("symbol %s is declared more than once in %s", s.symbolName, packageDir)
					}
					s.declaration = d
				}
				continue
			}

			// Select a top-level function by name
			if d.Recv == nil && d.Name.Name == s.symbolName {
				if !d.Name.IsExported() {
					return fmt.Errorf("func %s is not exported", s.symbolName)
				}
				if s.declaration != nil {
					return fmt.Errorf("symbol %s is declared more than once in %s", s.symbolName, packageDir)
				}
				s.declaration = d
				continue
			}

			// Collect methods when the selected symbol is their receiver type
			if d.Recv != nil && receiverTypeName(d) == s.receiverName {
				s.methods = append(s.methods, d)
			}

		}
	}

	return nil
}

func (s *symbolSelection) addConstDecl(decl *ast.GenDecl, packageDir string) error {
	if s.isMethod {
		return nil
	}

	for _, resolved := range resolveConstSpecs(decl) {
		candidate := resolved.spec
		for i, name := range candidate.Names {
			if name.Name != s.symbolName {
				continue
			}
			if !name.IsExported() {
				return fmt.Errorf("constant %s is not exported", s.symbolName)
			}
			if s.declaration != nil {
				return fmt.Errorf("symbol %s is declared more than once in %s", s.symbolName, packageDir)
			}
			if i >= len(candidate.Values) {
				return fmt.Errorf("constant %s has no value", s.symbolName)
			}

			if _, _, ok := formatConstantValue(candidate.Values[i], candidate.Type); !ok {
				return fmt.Errorf("constant %s has an unsupported value", s.symbolName)
			}

			// Narrow a multi-name spec to just the selected constant.
			selected := *candidate
			selected.Names = []*ast.Ident{name}
			selected.Values = []ast.Expr{candidate.Values[i]}

			s.declaration = &ast.GenDecl{
				Doc:   decl.Doc,
				Tok:   token.CONST,
				Specs: []ast.Spec{&selected},
			}
			return nil
		}
	}

	return nil
}

func (s *symbolSelection) declarations(packageDir string) ([]ast.Decl, error) {
	if s.declaration == nil {
		return nil, fmt.Errorf("exported symbol %s not found in %s", s.symbolName, packageDir)
	}

	decls := []ast.Decl{s.declaration}
	for _, method := range s.methods {
		decls = append(decls, method)
	}

	return decls, nil
}

func parsePackageFiles(packageDir string, entries []os.DirEntry, visit func(*ast.File) error) error {
	// Parse all Go files for the type and its methods
	fset := token.NewFileSet()
	var packageName string

	// Loop through files
	for _, entry := range entries {
		name := entry.Name()

		// Skip non-Go files and tests
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		// Respect build constraints and the current GOOS/GOARCH
		matches, err := build.Default.MatchFile(packageDir, name)
		if err != nil {
			return fmt.Errorf("check build constraints for %s: %w", name, err)
		}
		if !matches {
			continue
		}

		// Parse the Go file
		path := filepath.Join(packageDir, name)
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}

		// Check package name
		if packageName == "" {
			packageName = file.Name.Name
		} else if packageName != file.Name.Name {
			return fmt.Errorf("package mismatch in %s: got %s, want %s", path, file.Name.Name, packageName)
		}

		// Attach comments to struct fields
		attachFieldComments(fset, file)

		if err := visit(file); err != nil {
			return err
		}
	}

	return nil
}
