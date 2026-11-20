package luacats

import (
	"bytes"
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

// Generate parses one Go source file from `src` and writes its LuaCATS definitions to `dst`.
// filename is used for parser diagnostics only. Generate does not close `src` or `dst`.
// It writes nothing if parsing fails, a write error may leave partial output.
func Generate(filename string, src io.Reader, dst io.Writer) error {

	// Check for nil source reader
	if src == nil {
		return fmt.Errorf("source reader is nil")
	}

	// Crete a new FileSet for position information. Positions are relative to the fset
	fset := token.NewFileSet()

	// Parse the file into an AST
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("parse %s: %w", filename, err)
	}

	// Attach comments to fields if missing
	attachFieldComments(fset, file)

	// Process the AST and write LuaCATS output directly to the destination
	return processDecls(file.Decls, dst)
}

// GenerateFromFile opens source, generates its LuaCATS definitions, and writes them to dst.
// It closes the source file but does *not* close dst.
func GenerateFromFile(source string, dst io.Writer) error {

	// Open the source file for reading
	file, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}

	// Delegate to Generate the LuaCATS output in the dst writer
	generateErr := Generate(source, file, dst)
	closeErr := file.Close()

	// Check for errors from generate and close
	if generateErr != nil {
		return generateErr
	}
	if closeErr != nil {
		return fmt.Errorf("close %s: %w", source, closeErr)
	}

	return nil
}

// GenerateFileFromFile reads source file and writes its LuaCATS definitions to the target file.
// It overwrites an existing target after successfully parsing the source file and rejects
// targets that refer to the same file as source. A write error may leave partial output.
func GenerateFileFromFile(source, target string) (err error) {

	// Open the source file for reading
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}

	// Defer closing the input file
	defer func() {
		if closeErr := input.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close %s: %w", source, closeErr)
		}
	}()

	// Get source info for later comparison
	sourceInfo, err := input.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", source, err)
	}

	// Generate LuaCATS definitions into a buffer
	var output bytes.Buffer
	if err := Generate(source, input, &output); err != nil {
		return err
	}

	// Open target without truncating so we can check the actual destination file
	dest, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		return fmt.Errorf("open %s: %w", target, err)
	}

	// Defer closing the target file
	defer func() {
		if closeErr := dest.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close %s: %w", target, closeErr)
		}
	}()

	// Get target info for comparison
	destInfo, err := dest.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", target, err)
	}

	// If source and target are the same, error out
	if os.SameFile(sourceInfo, destInfo) {
		return fmt.Errorf("source and target are the same file!")
	}

	// Truncate the target before writing
	if err := dest.Truncate(0); err != nil {
		return fmt.Errorf("truncate %s: %w", target, err)
	}

	// Write buffer to target file
	if _, err := io.Copy(dest, &output); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}

	// All done
	return nil
}

// GenerateSymbol writes LuaCATS definitions for a given symbol.
// GenerateSymbol does not close dst.
func GenerateSymbol(packageDir, typeName string, dst io.Writer) error {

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

	// Create a new symbol selection for the type
	selection, err := newSymbolSelection(typeName)
	if err != nil {
		return err
	}

	if err := parsePackageFiles(packageDir, entries, func(file *ast.File) error {
		// Add file to selection
		if err := selection.addFile(file, packageDir); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	// Get all relevant decls from selection
	decls, err := selection.declarations(packageDir)
	if err != nil {
		return err
	}

	// Generate LuaCATS output directly to the destination
	if err := processDecls(decls, dst); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}
	return nil
}

// Returns the type name of the receiver for a method, if any
func receiverTypeName(decl *ast.FuncDecl) string {

	// No receiver
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return ""
	}

	// Get the receiver type
	receiver := decl.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}

	// Handle pointer receivers
	switch receiver := receiver.(type) {
	case *ast.Ident:
		return receiver.Name
	case *ast.IndexExpr:
		if name, ok := receiver.X.(*ast.Ident); ok {
			return name.Name
		}
	case *ast.IndexListExpr:
		if name, ok := receiver.X.(*ast.Ident); ok {
			return name.Name
		}
	}

	return ""
}

// Renders LuaCATS for decls
func processDecls(decls []ast.Decl, w io.Writer) error {

	// Write the `---@meta` header
	if _, err := fmt.Fprintf(w, "---@meta\n\n"); err != nil {
		return err
	}

	// Process each declaration
	for _, decl := range decls {
		switch d := decl.(type) {

		// Generic Declarations: Types, Structs, Consts, Vars
		case *ast.GenDecl:
			// skip non-type declarations
			if d.Tok != token.TYPE {
				continue
			}

			for _, spec := range d.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if err := generateTypeDocs(typeSpec, d.Doc, w); err != nil {
					return err
				}
			}

		// Function Declarations: (standalone functions and methods)
		case *ast.FuncDecl:
			if err := generateFuncDocs(d, w); err != nil {
				return err
			}
		}
	}
	return nil
}

func generateTypeDocs(spec *ast.TypeSpec, fallbackDoc *ast.CommentGroup, w io.Writer) error {
	if !spec.Name.IsExported() {
		return nil
	}

	doc := fallbackDoc
	if spec.Doc != nil {
		doc = spec.Doc
	}

	switch t := spec.Type.(type) {
	case *ast.StructType:
		return generateStructDocs(spec.Name.Name, doc, t, w)

	case *ast.InterfaceType:
		return generateInterfaceDocs(spec.Name.Name, doc, t, w)

	default:
		return generateAliasDocs(spec.Name.Name, doc, t, w)
	}
}

func generateAliasDocs(name string, doc *ast.CommentGroup, t ast.Expr, dst io.Writer) error {
	if doc != nil {
		for line := range strings.SplitSeq(strings.TrimSpace(doc.Text()), "\n") {
			if _, err := fmt.Fprintf(dst, "--- %s\n", line); err != nil {
				return fmt.Errorf("write LuaCATS output: %w", err)
			}
		}
	}

	if _, err := fmt.Fprintf(dst, "---@alias %s %s\n\n", name, goTypeToLua(t)); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}

	return nil
}

type symbolSelection struct {
	typeName     string
	receiverName string
	methodName   string
	isMethod     bool
	declaration  ast.Decl
	methods      []*ast.FuncDecl
}

func newSymbolSelection(typeName string) (*symbolSelection, error) {
	receiverName, methodName, isMethod := strings.Cut(typeName, ".")
	if isMethod && (receiverName == "" || methodName == "" || strings.Contains(methodName, ".")) {
		return nil, fmt.Errorf("invalid method selector %q", typeName)
	}

	return &symbolSelection{
		typeName:     typeName,
		receiverName: receiverName,
		methodName:   methodName,
		isMethod:     isMethod,
	}, nil
}

func (s *symbolSelection) addFile(file *ast.File, packageDir string) error {
	// Collect type and methods
	for _, decl := range file.Decls {
		switch d := decl.(type) {

		// Handle type declarations
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)

				// Skip if not the type we're looking for
				if !ok || typeSpec.Name.Name != s.typeName {
					continue
				}

				// Must be exported
				if !typeSpec.Name.IsExported() {
					return fmt.Errorf("type %s is not exported", s.typeName)
				}

				// Must not be declared twice
				if s.declaration != nil {
					return fmt.Errorf("type %s is declared more than once in %s", s.typeName, packageDir)
				}

				// Use doc from type or declaration
				doc := d.Doc
				if typeSpec.Doc != nil {
					doc = typeSpec.Doc
				}

				// Save the selected declaration
				s.declaration = &ast.GenDecl{
					Doc:   doc,
					Tok:   d.Tok,
					Specs: []ast.Spec{typeSpec},
				}
			}

		case *ast.FuncDecl:
			// Handle method selector
			if s.isMethod {
				if d.Recv != nil && receiverTypeName(d) == s.receiverName && d.Name.Name == s.methodName {
					if !d.Name.IsExported() {
						return fmt.Errorf("method %s is not exported", s.typeName)
					}
					if s.declaration != nil {
						return fmt.Errorf("symbol %s is declared more than once in %s", s.typeName, packageDir)
					}
					s.declaration = d
				}
				continue
			}

			// Select a top-level function by name
			if d.Recv == nil && d.Name.Name == s.typeName {
				if !d.Name.IsExported() {
					return fmt.Errorf("func %s is not exported", s.typeName)
				}
				if s.declaration != nil {
					return fmt.Errorf("symbol %s is declared more than once in %s", s.typeName, packageDir)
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

func (s *symbolSelection) declarations(packageDir string) ([]ast.Decl, error) {
	if s.declaration == nil {
		return nil, fmt.Errorf("exported symbol %s not found in %s", s.typeName, packageDir)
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
