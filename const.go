package luacats

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"io"
	"math"
	"strconv"
	"strings"
)

type resolvedConstSpec struct {
	spec *ast.ValueSpec
	// iotaIndex is this ConstSpec's position in the declaration.
	iotaIndex int
}

// resolveConstSpecs applies inherited values and types to constant specs.
func resolveConstSpecs(decl *ast.GenDecl) []resolvedConstSpec {
	var resolved []resolvedConstSpec
	var previous *ast.ValueSpec

	for iotaIndex, rawSpec := range decl.Specs {
		spec, ok := rawSpec.(*ast.ValueSpec)
		if !ok {
			continue
		}

		candidate := spec
		if len(spec.Values) > 0 {
			previous = spec
		} else if previous != nil {
			inherited := *spec
			inherited.Values = previous.Values
			inherited.Type = previous.Type
			candidate = &inherited
		}

		// Replace direct iota expressions in a copy so we don't mutate another spec
		var copied bool
		for i, value := range candidate.Values {
			ident, ok := value.(*ast.Ident)
			if !ok || ident.Name != "iota" {
				continue
			}

			if !copied {
				copy := *candidate
				copy.Values = append([]ast.Expr(nil), candidate.Values...)
				candidate = &copy
				copied = true
			}

			candidate.Values[i] = &ast.BasicLit{
				Kind:  token.INT,
				Value: fmt.Sprint(iotaIndex),
			}
		}

		resolved = append(resolved, resolvedConstSpec{
			spec:      candidate,
			iotaIndex: iotaIndex,
		})
	}

	return resolved
}

// generateConstDocs writes Lua docs for Go constants
func generateConstDocs(spec *ast.ValueSpec, fallbackDoc *ast.CommentGroup, ctx generationContext, w io.Writer) error {
	// Skip declarations without matching names and values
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

		luaValue, luaType, ok := formatConstantValue(spec.Values[i], spec.Type, ctx)
		if !ok {
			continue
		}

		if err := writeDocComment(w, doc); err != nil {
			return err
		}

		if _, err := fmt.Fprintf(w, "---@type %s\n%s = %s\n\n", luaType, ctx.qualify(name.Name), luaValue); err != nil {
			return err
		}
	}

	return nil
}

// formatConstantValue returns a supported constant's Lua value and type
func formatConstantValue(expr ast.Expr, declaredType ast.Expr, ctx generationContext) (luaValue, luaType string, ok bool) {
	switch value := expr.(type) {
	case *ast.BasicLit:
		if value.Kind == token.STRING {
			parsed := constant.MakeFromLiteral(value.Value, token.STRING, 0)
			if parsed.Kind() != constant.String {
				return "", "", false
			}

			luaValue = quoteLuaString(constant.StringVal(parsed))
			luaType = "string"
		} else {
			luaValue, ok = formatNumericConstant(value, declaredType)
			if !ok {
				return "", "", false
			}

			luaType = "integer"
			if value.Kind == token.FLOAT {
				luaType = "number"
			}
		}

	case *ast.Ident:
		if value.Name != "true" && value.Name != "false" {
			return "", "", false
		}

		luaValue = value.Name
		luaType = "boolean"

	default:
		return "", "", false
	}

	if declaredType != nil {
		luaType = goTypeToLua(declaredType, ctx)
	}

	return luaValue, luaType, true
}

// formatNumericConstant converts supported Go numeric literals to Lua syntax
func formatNumericConstant(literal *ast.BasicLit, declaredType ast.Expr) (string, bool) {
	if literal.Kind != token.INT && literal.Kind != token.FLOAT {
		return "", false
	}

	value := constant.MakeFromLiteral(literal.Value, literal.Kind, 0)
	if value.Kind() == constant.Unknown {
		return "", false
	}

	typeName := ""
	if ident, ok := declaredType.(*ast.Ident); ok {
		typeName = ident.Name
	}

	var number float64
	switch {
	case typeName == "float32":
		rounded, _ := constant.Float32Val(value)
		number = float64(rounded)

	case typeName == "float64" || (literal.Kind == token.FLOAT && declaredType == nil):
		number, _ = constant.Float64Val(value)

	case literal.Kind == token.INT:
		// Preserve the existing behaviour for integer literals
		return value.ExactString(), true

	default:
		// Other explicitly typed float literals need type resolution
		return "", false
	}

	// Avoid emitting infinity or silently replacing a non-zero value with zero
	if math.IsInf(number, 0) || (number == 0 && constant.Sign(value) != 0) {
		return "", false
	}

	return strconv.FormatFloat(number, 'f', -1, 64), true
}

// quoteLuaString encodes a Go string as a Lua 5.1-compatible string literal.
func quoteLuaString(value string) string {
	var result strings.Builder
	result.WriteByte('"')

	for i := 0; i < len(value); i++ {
		b := value[i]

		switch {
		case b == '"' || b == '\\':
			result.WriteByte('\\')
			result.WriteByte(b)

		case b < 32 || b >= 127:
			// Three digits prevent a following digit from joining the escape.
			fmt.Fprintf(&result, "\\%03d", b)

		default:
			result.WriteByte(b)
		}
	}

	result.WriteByte('"')
	return result.String()
}
