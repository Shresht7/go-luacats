package luacats

import (
	"fmt"
	"go/ast"
	"strings"
)

// Generate LuaCATS docs for methods and functions
func (r *renderer) generateFuncDocs(d *ast.FuncDecl) error {
	if !d.Name.IsExported() {
		return nil
	}

	// Determine the Receiver struct (e.g. func (b *Buffer) ... -> Buffer)
	recvType := receiverTypeName(d)
	name := d.Name.Name
	if recvType == "" {
		name = r.ctx.qualify(name)
	} else {
		recvType = r.ctx.qualify(recvType)
	}

	return r.writeFuncDocs(name, recvType, d.Doc, d.Type)
}

// Write LuaCATS docs for a function or method
func (r *renderer) writeFuncDocs(
	name string,
	recvType string,
	doc *ast.CommentGroup,
	funcType *ast.FuncType,
) error {
	// Docstrings
	if err := writeDocComment(r.dst, doc); err != nil {
		return err
	}

	// Parameters
	var paramNames []string
	paramIndex := 0
	usedParamNames := make(map[string]struct{})

	if funcType.Params != nil {
		for _, param := range funcType.Params.List {
			desc := fieldDescription(param)

			// Handle Variadic Parameters (...)
			if variadic, ok := param.Type.(*ast.Ellipsis); ok {
				luaType := r.goTypeToLua(variadic.Elt)
				if err := writeTypeAnnotation(r.dst, "---@param", "...", luaType, desc); err != nil {
					return err
				}
				paramNames = append(paramNames, "...")
				continue
			}

			// Handle normal parameters
			luaType := r.goTypeToLua(param.Type)
			if len(param.Names) > 0 {
				for _, name := range param.Names {
					paramIndex++
					paramName := luaIdentifierName(name.Name, usedParamNames)
					paramNames = append(paramNames, paramName)
					if err := writeTypeAnnotation(r.dst, "---@param", paramName, luaType, desc); err != nil {
						return err
					}
				}
			} else {
				// Unnamed parameters, use argN
				paramIndex++
				paramName := luaIdentifierName(fmt.Sprintf("arg%d", paramIndex), usedParamNames)
				paramNames = append(paramNames, paramName)
				if err := writeTypeAnnotation(r.dst, "---@param", paramName, luaType, desc); err != nil {
					return err
				}
			}
		}
	}

	// Returns
	if funcType.Results != nil {
		usedResultNames := make(map[string]struct{})
		for _, res := range funcType.Results.List {
			if len(res.Names) > 0 {
				for _, name := range res.Names {
					resultName := luaIdentifierName(name.Name, usedResultNames)
					if _, err := fmt.Fprintf(r.dst, "---@return %s %s\n", r.goTypeToLua(res.Type), resultName); err != nil {
						return err
					}
				}
			} else if _, err := fmt.Fprintf(r.dst, "---@return %s\n", r.goTypeToLua(res.Type)); err != nil {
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
	_, err := fmt.Fprintf(r.dst, "function %s%s(%s) end\n\n", recvPart, name, paramsJoined)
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
