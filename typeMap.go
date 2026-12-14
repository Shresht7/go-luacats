package luacats

import (
	"fmt"
	"go/ast"
	"strings"
)

// Translates Go AST expressions into LuaCATS type strings
func goTypeToLua(t ast.Expr, ctx generationContext) string {
	switch t := t.(type) {

	// Identifiers (basic types and custom structs)
	case *ast.Ident:
		switch t.Name {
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
			if ctx.namespace != "" && ctx.types[t.Name] {
				return ctx.namespace + "." + t.Name
			}
			return t.Name // Custom structs (e.g. "Point", "Line", "Rect")
		}

	// Arrays and slices
	case *ast.ArrayType:
		return goTypeToLua(t.Elt, ctx) + "[]" // e.g. A []Point becomes Point[] in LuaCATS

	// Maps
	case *ast.MapType:
		return fmt.Sprintf("table<%s,%s>", goTypeToLua(t.Key, ctx), goTypeToLua(t.Value, ctx))

	// Pointers
	case *ast.StarExpr:
		return goTypeToLua(t.X, ctx) // Pointers are just the type itself in LuaCATS (drop the *)

	// Selector expressions (e.g. pkg.Type)
	case *ast.SelectorExpr:
		// Use an empty context so a package.Type isn't mistaken for a local type that should become namespace.Type
		return goTypeToLua(t.Sel, generationContext{}) // Drop the pkg prefix

	// Interface types
	case *ast.InterfaceType:
		return "any"

	// Function Types
	case *ast.FuncType:
		return funcTypeToLua(t, ctx)

	// Fallback to "any" type
	default:
		return "any"
	}
}

// Converts Go func type to LuaCATS signature
// e.g. func(int) string -> fun(arg1: integer): string
func funcTypeToLua(t *ast.FuncType, ctx generationContext) string {
	var params []string // The list of parameters
	paramIndex := 0     // The current parameter number
	usedParamNames := make(map[string]any)

	// Handle function parameters
	if t.Params != nil {
		for _, param := range t.Params.List {

			// Handle Variadic Parameters (...)
			if variadic, ok := param.Type.(*ast.Ellipsis); ok {
				params = append(params, "...: "+goTypeToLua(variadic.Elt, ctx))
				continue
			}

			// Determine parameter's Lua type
			luaType := goTypeToLua(param.Type, ctx)

			// If unnamed parameter, use arg1, arg2...
			if len(param.Names) == 0 {
				paramIndex++
				name := luaParameterName(fmt.Sprintf("arg%d", paramIndex), usedParamNames)
				params = append(params, fmt.Sprintf("%s: %s", name, luaType))
				continue
			}

			// Named parameters
			for _, name := range param.Names {
				paramIndex++
				paramName := luaParameterName(name.Name, usedParamNames)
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
	for _, result := range t.Results.List {
		luaType := goTypeToLua(result.Type, ctx)

		if len(result.Names) == 0 {
			results = append(results, luaType)
			continue
		}

		for _, name := range result.Names {
			results = append(results, fmt.Sprintf("%s: %s", name.Name, luaType))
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
