package luacats

import (
	"fmt"
	"go/ast"
	"io"
)

// Generate LuaCATS docs for Go structs
func generateStructDocs(name string, doc *ast.CommentGroup, structType *ast.StructType, w io.Writer) error {

	// Write struct doc comments
	if err := writeDocComment(w, doc); err != nil {
		return err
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

// Returns the name of an embedded type if possible, else false
// Only handles simple identifiers and pointers to them
func embeddedTypeName(expr ast.Expr) (string, bool) {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name, true
	case *ast.StarExpr:
		name, ok := expr.X.(*ast.Ident)
		if ok {
			return name.Name, true
		}
	}
	return "", false
}

// documentedField keeps the information needed to write one LuaCATS field annotation,
// including the original Go field for its type and comment.
type documentedField struct {
	name string     // field name
	typ  ast.Expr   // field type
	doc  *ast.Field // field doc comment
}

// TODO: Consider what to do about the embedded inner field itself. e.g. Outer.ID and Outer.Inner.ID

func collectStructField(
	structType *ast.StructType,
	structs map[string]*ast.StructType,
) []documentedField {

	// candidate records fields in declaration order.
	// The promoted flag lets the final pass treat embedded fields differently from direct fields.
	type candidate struct {
		field    documentedField
		promoted bool
	}

	// List of all candidates
	var candidates []candidate

	// A direct field is one declared in the struct itself
	// A direct field takes precedence over a promoted field with the same name
	directNames := make(map[string]bool)

	// The count of promoted fields with this name. Used to skip duplicates
	promotedCounts := make(map[string]int)

	// Iterate over all fields in the struct
	for _, field := range structType.Fields.List {
		if len(field.Names) > 0 {

			// Named fields are declared directly on this struct
			for _, name := range field.Names {
				if !name.IsExported() {
					continue // Skip unexported fields
				}

				directNames[name.Name] = true
				candidates = append(candidates, candidate{
					field: documentedField{
						name: name.Name,
						typ:  field.Type,
						doc:  field,
					},
				})
			}
			continue // done with named fields
		}

		// An unnamed field is an embedded field.
		embeddedName, ok := embeddedTypeName(field.Type)
		if !ok {
			continue
		}

		// Resolve its local struct type
		embeddedStruct := structs[embeddedName]
		if embeddedStruct == nil || embeddedStruct.Fields == nil {
			continue
		}

		// Collect promoted fields from the embedded struct
		// NOTE: this does not recurse into further embedded structs
		for _, embeddedField := range embeddedStruct.Fields.List {
			for _, name := range embeddedField.Names {
				if !name.IsExported() {
					continue // skip unexported
				}

				promotedCounts[name.Name]++ // Track count of this promoted field
				candidates = append(candidates, candidate{
					field: documentedField{
						name: name.Name,
						typ:  embeddedField.Type,
						doc:  embeddedField,
					},
					promoted: true, // Mark as promoted field
				})
			}
		}
	}

	// Filter shadowed or ambiguous promoted fields.
	// Iterating candidates keeps the remaining fields in their original declaration order
	fields := make([]documentedField, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.promoted && (directNames[candidate.field.name] || promotedCounts[candidate.field.name] > 1) {
			continue // skip shadowed or duplicate promoted fields
		}
		fields = append(fields, candidate.field)
	}

	return fields
}
