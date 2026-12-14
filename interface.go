package luacats

import (
	"fmt"
	"go/ast"
)

// generateInterfaceDocs emits an interface and its directly delcared methods
func (r *renderer) generateInterfaceDocs(name string, doc *ast.CommentGroup, iface *ast.InterfaceType) error {
	// Write interface doc comments
	if err := writeDocComment(r.dst, doc); err != nil {
		return err
	}

	luaName := r.ctx.qualify(name)
	if _, err := fmt.Fprintf(r.dst, "---@class %s\n", luaName); err != nil {
		return err
	}
	if r.ctx.namespace == "" {
		if _, err := fmt.Fprintf(r.dst, "local %s = {}\n\n", name); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintln(r.dst); err != nil {
		return err
	}

	for _, method := range collectInterfaceMethods(iface, r.ctx.interfaces) {
		if err := r.writeFuncDocs(method.name, luaName, method.doc, method.typ); err != nil {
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
