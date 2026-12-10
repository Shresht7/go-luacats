package luacats

import (
	"fmt"
	"go/ast"
	"io"
)

// generateInterfaceDocs emits an interface and its directly delcared methods
func generateInterfaceDocs(name string, doc *ast.CommentGroup, iface *ast.InterfaceType, w io.Writer) error {
	// Write interface doc comments
	if err := writeDocComment(w, doc); err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "---@class %s\nlocal %s = {}\n\n", name, name); err != nil {
		return err
	}

	for _, field := range iface.Methods.List {
		methodType, ok := field.Type.(*ast.FuncType)
		if !ok {
			continue // TODO: Embedded interfaces are not handled yet
		}

		for _, methodName := range field.Names {
			if !methodName.IsExported() {
				continue
			}

			if err := writeFuncDocs(w, methodName.Name, name, field.Doc, methodType); err != nil {
				return err
			}
		}
	}

	return nil
}
