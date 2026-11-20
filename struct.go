package luacats

import (
	"fmt"
	"go/ast"
	"io"
	"strings"
)

// Generate LuaCATS docs for Go structs
func generateStructDocs(name string, doc *ast.CommentGroup, structType *ast.StructType, w io.Writer) error {
	if doc != nil {
		for _, line := range strings.Split(strings.TrimSpace(doc.Text()), "\n") {
			if _, err := fmt.Fprintf(w, "--- %s\n", line); err != nil {
				return err
			}
		}
	}

	// Create ---@class doc for the struct
	if _, err := fmt.Fprintf(w, "---@class %s\n", name); err != nil {
		return err
	}

	for _, field := range structType.Fields.List {
		// A field can have multiple declarations (e.g. X, Y int)
		for _, name := range field.Names {
			if name.IsExported() {
				// Create ---@field doc for each field
				if err := writeTypeAnnotation(w, "---@field", name.Name, goTypeToLua(field.Type), fieldDescription(field)); err != nil {
					return err
				}
			}
		}
	}
	// Instantiate the local table so that we can attach methods to it
	if _, err := fmt.Fprintf(w, "local %s = {}\n\n", name); err != nil {
		return err
	}

	return nil
}
