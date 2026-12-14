package luacats

import (
	"fmt"
	"go/ast"
	"strings"
)

// Translates Go AST expressions into LuaCATS type strings
func (r *renderer) goTypeToLua(t ast.Expr) string {
	switch t := t.(type) {

	// Identifiers (basic types and custom structs)
	case *ast.Ident:
		return r.identifierToLua(t.Name, true)

	// Arrays and slices
	case *ast.ArrayType:
		return r.goTypeToLua(t.Elt) + "[]" // e.g. A []Point becomes Point[] in LuaCATS

	// Maps
	case *ast.MapType:
		return fmt.Sprintf("table<%s,%s>", r.goTypeToLua(t.Key), r.goTypeToLua(t.Value))

	// Pointers
	case *ast.StarExpr:
		return r.goTypeToLua(t.X) // Pointers are just the type itself in LuaCATS (drop the *)

	// Selector expressions (e.g. pkg.Type)
	case *ast.SelectorExpr:
		return r.identifierToLua(t.Sel.Name, false) // Drop the pkg prefix without local qualification

	// Interface types
	case *ast.InterfaceType:
		return "any"

	// Function Types
	case *ast.FuncType:
		return r.funcTypeToLua(t)

	// Fallback to "any" type
	default:
		return "any"
	}
}

func (r *renderer) identifierToLua(name string, qualifyLocal bool) string {
	switch name {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "rune", "byte":
		return "integer"
	case "float32", "float64":
		return "number"
	case "bool":
		return "boolean"
	case "string":
		return "string"
	case "error":
		return "any" // Lua doesn't have an equivalent type
	default:
		if qualifyLocal && r.ctx.namespace != "" && r.ctx.types[name] {
			return r.ctx.namespace + "." + name
		}
		return name // Custom structs (e.g. "Point", "Line", "Rect")
	}
}

// Converts Go func type to LuaCATS signature
// e.g. func(int) string -> fun(arg1: integer): string
func (r *renderer) funcTypeToLua(t *ast.FuncType) string {
	var params []string // The list of parameters
	paramIndex := 0     // The current parameter number
	usedParamNames := make(map[string]struct{})

	// Handle function parameters
	if t.Params != nil {
		for _, param := range t.Params.List {

			// Handle Variadic Parameters (...)
			if variadic, ok := param.Type.(*ast.Ellipsis); ok {
				params = append(params, "...: "+r.goTypeToLua(variadic.Elt))
				continue
			}

			// Determine parameter's Lua type
			luaType := r.goTypeToLua(param.Type)

			// If unnamed parameter, use arg1, arg2...
			if len(param.Names) == 0 {
				paramIndex++
				name := luaIdentifierName(fmt.Sprintf("arg%d", paramIndex), usedParamNames)
				params = append(params, fmt.Sprintf("%s: %s", name, luaType))
				continue
			}

			// Named parameters
			for _, name := range param.Names {
				paramIndex++
				paramName := luaIdentifierName(name.Name, usedParamNames)
				params = append(params, fmt.Sprintf("%s: %s", paramName, luaType))
			}
		}
	}

	// Construct the function signature
	signature := "fun(" + strings.Join(params, ", ") + ")"
	if t.Results == nil {
		return signature
	}

	// Handle return types
	var results []string
	usedResultNames := make(map[string]struct{})
	for _, result := range t.Results.List {
		luaType := r.goTypeToLua(result.Type)

		if len(result.Names) == 0 {
			results = append(results, luaType)
			continue
		}

		for _, name := range result.Names {
			resultName := luaIdentifierName(name.Name, usedResultNames)
			results = append(results, fmt.Sprintf("%s: %s", resultName, luaType))
		}
	}

	// Append return types to the signature
	switch len(results) {
	case 1:
		signature += ": " + results[0]
	case 2:
		signature += ":(" + strings.Join(results, ", ") + ")"
	default:
		if len(results) > 2 {
			signature += ":(" + strings.Join(results, ", ") + ")"
		}
	}

	return signature
}
