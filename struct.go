package luacats

import (
	"fmt"
	"go/ast"
	"io"
)

// Generate LuaCATS docs for Go structs
func generateStructDocs(
	name string,
	doc *ast.CommentGroup,
	structType *ast.StructType,
	ctx generationContext,
	w io.Writer,
) error {

	// Write struct doc comments
	if err := writeDocComment(w, doc); err != nil {
		return err
	}
	luaName := ctx.qualify(name)

	// Create ---@class doc for the struct
	if _, err := fmt.Fprintf(w, "---@class %s\n", luaName); err != nil {
		return err
	}

	fields, promotedMethods := collectStructMembers(name, structType, ctx.structs, ctx.methods)

	for _, field := range fields {
		// Create ---@field doc for each field
		if err := writeTypeAnnotation(w, "---@field", field.name, goTypeToLua(field.typ, ctx), fieldDescription(field.doc)); err != nil {
			return err
		}
	}
	// Instantiate the local table so that we can attach methods to it
	if ctx.namespace == "" {
		_, err := fmt.Fprintf(w, "local %s = {}\n\n", name)
		if err != nil {
			return err
		}
	} else if _, err := fmt.Fprintf(w, "%s = %s or {}\n\n", luaName, luaName); err != nil {
		return err
	}

	// Write method docs for promoted methods
	for _, method := range promotedMethods {
		if err := writeFuncDocs(w, method.Name.Name, luaName, method.Doc, method.Type, ctx); err != nil {
			return err
		}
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

type embedNode struct {
	name      string
	rootIndex int
	path      map[string]bool
}

// collectStructMembers returns the documented fields and promoted methods for a
// struct, computing embedded promotion once.
//
// Promotion walks local embedded structs breadth-first by embedding depth.
// Go-like rules (local, one-package scope only):
//   - direct names on the root struct/method set shadow promoted names
//   - a name promoted at a shallower depth shadows the same name at deeper depths
//   - if the same name is promoted more than once at the same depth, it is ambiguous
//     and blocked (even from deeper levels)
//   - a field and method with the same promoted name at the same depth conflict
//   - cycles in embedding paths are ignored
//
// Returned fields are in root declaration order: direct named fields keep their
// position, and promoted fields appear at the position of the root embedding that
// introduced them. Promoted methods follow root embedding declaration order.
func collectStructMembers(
	structName string,
	structType *ast.StructType,
	structs map[string]*ast.StructType,
	methods map[string][]*ast.FuncDecl,
) ([]documentedField, []*ast.FuncDecl) {

	// collect direct field and method names
	directNames := make(map[string]bool)
	for _, field := range structType.Fields.List {
		for _, name := range field.Names {
			if name.IsExported() {
				directNames[name.Name] = true
			}
		}
	}
	for _, method := range methods[structName] {
		if method.Name.IsExported() {
			directNames[method.Name.Name] = true
		}
	}

	// seen names are either directly present, already promoted, or ambiguous/blocked.
	seen := make(map[string]bool)
	for name := range directNames {
		seen[name] = true
	}

	// Initial depth: embedded fields declared directly on the root struct.
	var level []embedNode
	for i, field := range structType.Fields.List {
		if len(field.Names) != 0 {
			continue
		}
		embeddedName, ok := embeddedTypeName(field.Type)
		if !ok || structs[embeddedName] == nil {
			continue
		}
		level = append(level, embedNode{
			name:      embeddedName,
			rootIndex: i,
			path:      map[string]bool{structName: true, embeddedName: true},
		})
	}

	promotedFieldsByRoot := map[int][]documentedField{}
	promotedMethodsByRoot := map[int][]*ast.FuncDecl{}
	for len(level) > 0 {
		level = promoteDepth(level, structs, methods, seen, promotedFieldsByRoot, promotedMethodsByRoot)
	}

	return mergeStructMembers(structType, promotedFieldsByRoot, promotedMethodsByRoot)
}

// promoteDepth resolves one embedding depth. It appends promoted members to the
// per-root maps, marks their names as seen (including ambiguous names, which
// block deeper levels), and returns the next depth's embed nodes.
func promoteDepth(
	level []embedNode,
	structs map[string]*ast.StructType,
	methods map[string][]*ast.FuncDecl,
	seen map[string]bool,
	promotedFieldsByRoot map[int][]documentedField,
	promotedMethodsByRoot map[int][]*ast.FuncDecl,
) []embedNode {

	type fieldCandidate struct {
		field     documentedField
		count     int
		rootIndex int
	}

	type methodCandidate struct {
		decl      *ast.FuncDecl
		count     int
		rootIndex int
	}

	fieldCands := map[string]*fieldCandidate{}
	methodCands := map[string]*methodCandidate{}
	fieldOrder := []string{}
	methodOrder := []string{}

	addField := func(name string, f documentedField, rootIndex int) {
		if c, ok := fieldCands[name]; ok {
			c.count++
			return
		}
		fieldOrder = append(fieldOrder, name)
		fieldCands[name] = &fieldCandidate{field: f, count: 1, rootIndex: rootIndex}
	}
	addMethod := func(name string, m *ast.FuncDecl, rootIndex int) {
		if c, ok := methodCands[name]; ok {
			c.count++
			return
		}
		methodOrder = append(methodOrder, name)
		methodCands[name] = &methodCandidate{decl: m, count: 1, rootIndex: rootIndex}
	}

	// Collect promoted candidates from all embeds at this depth.
	var next []embedNode
	for _, node := range level {
		embeddedStruct := structs[node.name]
		if embeddedStruct == nil {
			continue
		}

		for _, embeddedField := range embeddedStruct.Fields.List {
			if len(embeddedField.Names) > 0 {
				for _, fname := range embeddedField.Names {
					if !fname.IsExported() {
						continue
					}
					addField(fname.Name, documentedField{name: fname.Name, typ: embeddedField.Type, doc: embeddedField}, node.rootIndex)
				}
				continue
			}

			// Nested embedded struct (candidate for next depth).
			nextName, ok := embeddedTypeName(embeddedField.Type)
			if !ok || structs[nextName] == nil || node.path[nextName] {
				continue
			}
			path := make(map[string]bool, len(node.path)+1)
			for k, v := range node.path {
				path[k] = v
			}
			path[nextName] = true
			next = append(next, embedNode{name: nextName, rootIndex: node.rootIndex, path: path})
		}

		for _, method := range methods[node.name] {
			if method.Name.IsExported() {
				addMethod(method.Name.Name, method, node.rootIndex)
			}
		}
	}

	// Resolve this depth. Any name seen here (accepted or ambiguous) blocks deeper levels.
	for _, name := range fieldOrder {
		if seen[name] {
			continue
		}
		fc := fieldCands[name]
		mc := methodCands[name]
		seen[name] = true
		if fc.count > 1 || mc != nil {
			continue
		}
		promotedFieldsByRoot[fc.rootIndex] = append(promotedFieldsByRoot[fc.rootIndex], fc.field)
	}
	for _, name := range methodOrder {
		if seen[name] {
			continue
		}
		mc := methodCands[name]
		fc := fieldCands[name]
		seen[name] = true
		if mc.count > 1 || fc != nil {
			continue
		}
		promotedMethodsByRoot[mc.rootIndex] = append(promotedMethodsByRoot[mc.rootIndex], mc.decl)
	}

	return next
}

// mergeStructMembers combines direct struct fields with promoted fields and methods.
// Results are returned in root struct declaration order.
func mergeStructMembers(
	structType *ast.StructType,
	promotedFieldsByRoot map[int][]documentedField,
	promotedMethodsByRoot map[int][]*ast.FuncDecl,
) ([]documentedField, []*ast.FuncDecl) {

	// Merge direct fields and promoted fields in root declaration order.
	var fields []documentedField
	for i, field := range structType.Fields.List {
		if len(field.Names) > 0 {
			for _, fname := range field.Names {
				if !fname.IsExported() {
					continue
				}
				fields = append(fields, documentedField{name: fname.Name, typ: field.Type, doc: field})
			}
			continue
		}
		fields = append(fields, promotedFieldsByRoot[i]...)
	}

	var promotedMethods []*ast.FuncDecl
	for i, field := range structType.Fields.List {
		if len(field.Names) != 0 {
			continue
		}
		promotedMethods = append(promotedMethods, promotedMethodsByRoot[i]...)
	}

	return fields, promotedMethods

}
