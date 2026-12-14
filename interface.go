package luacats

import (
	"fmt"
	"go/ast"
	"io"
)

// generateInterfaceDocs emits an interface and its directly delcared methods
func generateInterfaceDocs(name string, doc *ast.CommentGroup, iface *ast.InterfaceType, ctx generationContext, w io.Writer) error {
	// Write interface doc comments
	if err := writeDocComment(w, doc); err != nil {
		return err
	}

	luaName := ctx.qualify(name)
	if _, err := fmt.Fprintf(w, "---@class %s\n", luaName); err != nil {
		return err
	}
	if ctx.namespace == "" {
		if _, err := fmt.Fprintf(w, "local %s = {}\n\n", name); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintf(w, "%s = %s or {}\n\n", luaName, luaName); err != nil {
		return err
	}

	for _, method := range collectInterfaceMethods(iface, ctx.interfaces) {
		if err := writeFuncDocs(w, method.name, luaName, method.doc, method.typ, ctx); err != nil {
			return err
		}
	}

	return nil
}

type documentedInterfaceMethods struct {
	name string
	typ  *ast.FuncType
	doc  *ast.CommentGroup
}

func collectInterfaceMethods(
	iface *ast.InterfaceType,
	interfaces map[string]*ast.InterfaceType,
) []documentedInterfaceMethods {

	var methods []documentedInterfaceMethods

	seen := make(map[string]bool)
	appendMethod := func(field *ast.Field) {
		methodType, ok := field.Type.(*ast.FuncType)
		if !ok {
			return
		}

		for _, name := range field.Names {
			if !name.IsExported() || seen[name.Name] {
				continue
			}

			seen[name.Name] = true
			methods = append(methods, documentedInterfaceMethods{
				name: name.Name,
				typ:  methodType,
				doc:  field.Doc,
			})
		}
	}

	for _, field := range iface.Methods.List {
		if _, ok := field.Type.(*ast.FuncType); ok {
			appendMethod(field)
			continue
		}

		embeddedName, ok := field.Type.(*ast.Ident)
		if !ok {
			continue
		}

		embeddedInterface := interfaces[embeddedName.Name]
		if embeddedInterface == nil {
			continue
		}

		// Include methods directly declared by the embedded interface only
		for _, embeddedMethod := range embeddedInterface.Methods.List {
			appendMethod(embeddedMethod)
		}
	}

	return methods
}
