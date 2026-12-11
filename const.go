package luacats

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"io"
)

// generateConstDocs renders a simple decimal integer constant
func generateConstDocs(spec *ast.ValueSpec, fallbackDoc *ast.CommentGroup, w io.Writer) error {
	// Inherited values are not handled
	if len(spec.Names) != len(spec.Values) {
		return nil
	}

	doc := fallbackDoc
	if spec.Doc != nil {
		doc = spec.Doc
	}

	for i, name := range spec.Names {

		if !name.IsExported() {
			continue
		}

		literal, ok := spec.Values[i].(*ast.BasicLit)
		if !ok || literal.Kind != token.INT {
			continue
		}

		value := constant.MakeFromLiteral(literal.Value, token.INT, 0)
		if value.Kind() != constant.Int {
			continue
		}

		luaType := "integer"
		if spec.Type != nil {
			luaType = goTypeToLua(spec.Type)
		}

		if err := writeDocComment(w, doc); err != nil {
			return err
		}

		if _, err := fmt.Fprintf(w, "---@type %s\n%s = %s\n\n", luaType, name.Name, value.ExactString()); err != nil {
			return err
		}
	}

	return nil
}
