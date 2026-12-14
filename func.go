package luacats

import (
	"fmt"
	"go/ast"
	"io"
	"strings"
)

// Generate LuaCATS docs for methods and functions
func generateFuncDocs(d *ast.FuncDecl, ctx generationContext, w io.Writer) error {
	if !d.Name.IsExported() {
		return nil
	}

	// Determine the Receiver struct (e.g. func (b *Buffer) ... -> Buffer)
	recvType := receiverTypeName(d)
	name := d.Name.Name
	if recvType == "" {
		name = ctx.qualify(name)
	} else {
		recvType = ctx.qualify(recvType)
	}

	return writeFuncDocs(w, name, recvType, d.Doc, d.Type, ctx)
}

// Write LuaCATS docs for a function or method
func writeFuncDocs(
	w io.Writer,
	name string,
	recvType string,
	doc *ast.CommentGroup,
	funcType *ast.FuncType,
	ctx generationContext,
) error {
	// Docstrings
	if err := writeDocComment(w, doc); err != nil {
		return err
	}

	// Parameters
	var paramNames []string
	paramIndex := 0
	usedParamNames := make(map[string]any)

	if funcType.Params != nil {
		for _, param := range funcType.Params.List {
			desc := fieldDescription(param)

			// Handle Variadic Parameters (...)
			if variadic, ok := param.Type.(*ast.Ellipsis); ok {
				luaType := goTypeToLua(variadic.Elt, ctx)
				if err := writeTypeAnnotation(w, "---@param", "...", luaType, desc); err != nil {
					return err
				}
				paramNames = append(paramNames, "...")
				continue
			}

			// Handle normal parameters
			luaType := goTypeToLua(param.Type, ctx)
			if len(param.Names) > 0 {
				for _, name := range param.Names {
					paramIndex++
					paramName := luaParameterName(name.Name, usedParamNames)
					paramNames = append(paramNames, paramName)
					if err := writeTypeAnnotation(w, "---@param", paramName, luaType, desc); err != nil {
						return err
					}
				}
			} else {
				// Unnamed parameters, use argN
				paramIndex++
				paramName := luaParameterName(fmt.Sprintf("arg%d", paramIndex), usedParamNames)
				paramNames = append(paramNames, paramName)
				if err := writeTypeAnnotation(w, "---@param", paramName, luaType, desc); err != nil {
					return err
				}
			}
		}
	}

	// Returns
	if funcType.Results != nil {
		for _, res := range funcType.Results.List {
			if len(res.Names) > 0 {
				for _, name := range res.Names {
					if _, err := fmt.Fprintf(w, "---@return %s %s\n", goTypeToLua(res.Type, ctx), name.Name); err != nil {
						return err
					}
				}
			} else if _, err := fmt.Fprintf(w, "---@return %s\n", goTypeToLua(res.Type, ctx)); err != nil {
				return err
			}
		}
	}

	// Print the Lua Function Definition
	paramsJoined := strings.Join(paramNames, ", ")
	recvPart := ""
	if recvType != "" {
		recvPart = recvType + ":"
	}
	_, err := fmt.Fprintf(w, "function %s%s(%s) end\n\n", recvPart, name, paramsJoined)
	return err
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

	// Handle different receiver types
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
