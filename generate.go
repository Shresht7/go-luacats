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

// Generate parses a Go source file from src and writes LuaCATS definitions to dst.
// filename is used only for parser diagnostics.
//
// Generate does not close src or dst.
// If parsing fails, it writes nothing; a write error may leave partial output.
func Generate(filename string, src io.Reader, dst io.Writer) error {

	// Check for nil source reader
	if src == nil {
		return fmt.Errorf("source reader is nil")
	}

	// Create a FileSet for parser position information
	fset := token.NewFileSet()

	// Parse the file into an AST
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("parse %s: %w", filename, err)
	}

	// Attach comments to fields if missing
	attachFieldComments(fset, file)

	// Process the AST and write LuaCATS output to dst
	return newRenderer(file.Decls, "", dst).processDecls(file.Decls)

}

// GenerateFromFile reads a Go source file and writes its LuaCATS definitions to dst
// It closes the source file but does not close dst
func GenerateFromFile(source string, dst io.Writer) error {

	// Open the source file for reading
	file, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}

	// Generate LuaCATS output, then close the source file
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

// GenerateFileFromFile reads a Go source file and writes its LuaCATS definitions to target.
// It parses before overwriting target, rejects targets that refer to the same file as source,
// and may leave partial output if writing fails.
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

type generationContext struct {
	namespace  string
	types      map[string]bool
	tables     []string
	structs    map[string]*ast.StructType
	methods    map[string][]*ast.FuncDecl
	interfaces map[string]*ast.InterfaceType
}

type renderer struct {
	ctx generationContext
	dst io.Writer
}

func (ctx generationContext) qualify(name string) string {
	if ctx.namespace == "" {
		return name
	}
	return ctx.namespace + "." + name
}

func collectGenerationContext(decls []ast.Decl) generationContext {
	context := generationContext{
		types:      make(map[string]bool),
		structs:    make(map[string]*ast.StructType),
		methods:    make(map[string][]*ast.FuncDecl),
		interfaces: make(map[string]*ast.InterfaceType),
	}

	for _, decl := range decls {
		switch decl := decl.(type) {

		case *ast.GenDecl:

			if decl.Tok != token.TYPE {
				continue
			}

			for _, spec := range decl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				context.types[typeSpec.Name.Name] = typeSpec.Name.IsExported()

				switch typ := typeSpec.Type.(type) {
				case *ast.StructType:
					context.structs[typeSpec.Name.Name] = typ
					if typeSpec.Name.IsExported() {
						context.tables = append(context.tables, typeSpec.Name.Name)
					}
				case *ast.InterfaceType:
					context.interfaces[typeSpec.Name.Name] = typ
					if typeSpec.Name.IsExported() {
						context.tables = append(context.tables, typeSpec.Name.Name)
					}
				}
			}

		case *ast.FuncDecl:
			if decl.Recv == nil {
				continue
			}
			if receiver := receiverTypeName(decl); receiver != "" {
				context.methods[receiver] = append(context.methods[receiver], decl)
			}
		}

	}
	return context
}

func newRenderer(contextDecls []ast.Decl, namespace string, dst io.Writer) *renderer {
	ctx := collectGenerationContext(contextDecls)
	ctx.namespace = namespace
	return &renderer{ctx: ctx, dst: dst}
}

// processDecls renders LuaCATS for the given declarations.
func (r *renderer) processDecls(decls []ast.Decl) error {
	ctx := r.ctx
	namespace := ctx.namespace
	w := r.dst

	if _, err := fmt.Fprint(w, "---@meta\n\n"); err != nil {
		return err
	}

	if namespace != "" {
		if _, err := fmt.Fprintf(w, "---@class %s\n%s = {}\n\n", namespace, namespace); err != nil {
			return err
		}
		for _, name := range ctx.tables {
			if _, err := fmt.Fprintf(w, "%s.%s = {}\n", namespace, name); err != nil {
				return err
			}
		}
		if len(ctx.tables) > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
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
					if err := generateTypeDocs(typeSpec, d.Doc, ctx, w); err != nil {
						return err
					}
				}
			case token.CONST:
				for _, resolved := range resolveConstSpecs(d) {
					if err := generateConstDocs(resolved.spec, d.Doc, ctx, w); err != nil {
						return err
					}
				}
			}

		// Function Declarations: (standalone functions and methods)
		case *ast.FuncDecl:
			if err := generateFuncDocs(d, ctx, w); err != nil {
				return err
			}
		}
	}
	return nil

}

func generateTypeDocs(
	spec *ast.TypeSpec,
	fallbackDoc *ast.CommentGroup,
	ctx generationContext,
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
		return generateStructDocs(spec.Name.Name, doc, t, ctx, w)

	case *ast.InterfaceType:
		return generateInterfaceDocs(spec.Name.Name, doc, t, ctx, w)

	default:
		return generateAliasDocs(spec.Name.Name, doc, t, ctx, w)
	}
}

func generateAliasDocs(name string, doc *ast.CommentGroup, t ast.Expr, ctx generationContext, dst io.Writer) error {
	if err := writeDocComment(dst, doc); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}

	if _, err := fmt.Fprintf(dst, "---@alias %s %s\n\n", ctx.qualify(name), goTypeToLua(t, ctx)); err != nil {
		return fmt.Errorf("write LuaCATS output: %w", err)
	}

	return nil
}
