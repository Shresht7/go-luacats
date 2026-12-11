package luacats

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"strconv"
)

// generateConstDocs renders a simple decimal integer constant
func generateConstDocs(spec *ast.ValueSpec, fallbackDoc *ast.CommentGroup, w io.Writer) error {
	// This first version handles only one name and one value
	if len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil
	}

	name := spec.Names[0]
	if !name.IsExported() {
		return nil
	}

	// Accept untyped constants and constants explicitly typed as int
	if spec.Type != nil {
		ident, ok := spec.Type.(*ast.Ident)
		if !ok || ident.Name != "int" {
			return nil
		}
	}

	literal, ok := spec.Values[0].(*ast.BasicLit)
	if !ok || literal.Kind != token.INT {
		return nil
	}

	value, err := strconv.ParseInt(literal.Value, 10, 64)
	if err != nil || strconv.FormatInt(value, 10) != literal.Value {
		return nil
	}

	// Keep values exactly representable by Lua runtimes using float64 numbers
	const maxExactInteger = 1<<53 - 1
	if value > maxExactInteger || value < -maxExactInteger {
		return nil
	}

	doc := fallbackDoc
	if spec.Doc != nil {
		doc = spec.Doc
	}

	if err := writeDocComment(w, doc); err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, "---@type integer\n%s = %d\n\n", name.Name, value)
	return err
}
