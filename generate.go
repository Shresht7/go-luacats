package luacats

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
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
	return processDecls(file.Decls, file.Decls, dst)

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

// Renders LuaCATS for decls
func processDecls(
	decls []ast.Decl,
	contextDecls []ast.Decl,
	w io.Writer,
) error {

	structs := collectStructTypes(contextDecls)
	methods := collectMethods(contextDecls)
	interfaces := collectInterfaceTypes(contextDecls)

	// Write the `---@meta` header
	if _, err := fmt.Fprintf(w, "---@meta\n\n"); err != nil {
		return err
	}

	// Process each declaration
	for _, decl := range decls {
		switch d := decl.(type) {

		// Generic Declarations: Types, Structs, Consts, Vars
		case *ast.GenDecl:

			switch d.Tok {
			case token.TYPE:
				for _, spec := range d.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if err := generateTypeDocs(typeSpec, d.Doc, structs, methods, interfaces, w); err != nil {
						return err
					}
				}
			case token.CONST:
				for _, resolved := range resolveConstSpecs(d) {
					if err := generateConstDocs(resolved.spec, d.Doc, w); err != nil {
						return err
					}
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

func generateTypeDocs(
	spec *ast.TypeSpec,
	fallbackDoc *ast.CommentGroup,
	structs map[string]*ast.StructType,
	methods map[string][]*ast.FuncDecl,
	interfaces map[string]*ast.InterfaceType,
	w io.Writer,
) error {
	if !spec.Name.IsExported() {
		return nil
	}

	doc := fallbackDoc
	if spec.Doc != nil {
		doc = spec.Doc
	}

	switch t := spec.Type.(type) {
	case *ast.StructType:
		return generateStructDocs(spec.Name.Name, doc, t, structs, methods, w)

	case *ast.InterfaceType:
		return generateInterfaceDocs(spec.Name.Name, doc, t, interfaces, w)

	default:
		return generateAliasDocs(spec.Name.Name, doc, t, w)
	}
}

func generateAliasDocs(name string, doc *ast.CommentGroup, t ast.Expr, dst io.Writer) error {
	if err := writeDocComment(dst, doc); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}

	if _, err := fmt.Fprintf(dst, "---@alias %s %s\n\n", name, goTypeToLua(t)); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}

	return nil
}

// collectStructTypes gathers all struct types in the file
func collectStructTypes(decls []ast.Decl) map[string]*ast.StructType {
	structs := make(map[string]*ast.StructType)

	for _, decl := range decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, sepc := range genDecl.Specs {
			typeSpec, ok := sepc.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if structType, ok := typeSpec.Type.(*ast.StructType); ok {
				structs[typeSpec.Name.Name] = structType
			}
		}
	}

	return structs
}

// collectMethods gathers methods by receiver type
func collectMethods(decls []ast.Decl) map[string][]*ast.FuncDecl {
	methods := make(map[string][]*ast.FuncDecl)

	for _, decl := range decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Recv == nil {
			continue
		}

		receiver := receiverTypeName(funcDecl)
		if receiver != "" {
			methods[receiver] = append(methods[receiver], funcDecl)
		}
	}

	return methods
}

// collectInterfaceTypes gathers all interface types in the file
func collectInterfaceTypes(decls []ast.Decl) map[string]*ast.InterfaceType {
	interfaces := make(map[string]*ast.InterfaceType)

	for _, decl := range decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if interfaceType, ok := typeSpec.Type.(*ast.InterfaceType); ok {
				interfaces[typeSpec.Name.Name] = interfaceType
			}
		}
	}

	return interfaces
}
