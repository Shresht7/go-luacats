package luacats

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"strings"
)

// Get field description from doc comments
func fieldDescription(field *ast.Field) string {
	if field.Doc == nil {
		return ""
	}
	return strings.Join(strings.Fields(field.Doc.Text()), " ")
}

// Write a type annotation line
func writeTypeAnnotation(w io.Writer, tag, name, luaType, desc string) error {
	if _, err := fmt.Fprintf(w, "%s %s %s", tag, name, luaType); err != nil {
		return err
	}
	if desc != "" {
		if _, err := fmt.Fprintf(w, " %s", desc); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}

// Attach doc comments to fields if missing
func attachFieldComments(fset *token.FileSet, file *ast.File) {
	commentMap := ast.NewCommentMap(fset, file, file.Comments)

	for node, groups := range commentMap {
		field, ok := node.(*ast.Field)
		if !ok || field.Doc != nil {
			continue
		}
		var comments []*ast.Comment
		for _, group := range groups {
			comments = append(comments, group.List...)
		}

		if len(comments) > 0 {
			field.Doc = &ast.CommentGroup{List: comments}
		}
	}
}

// Write doc comment lines to w
func writeDocComment(w io.Writer, doc *ast.CommentGroup) error {
	if doc == nil {
		return nil
	}

	for line := range strings.SplitSeq(strings.TrimSpace(doc.Text()), "\n") {
		if _, err := fmt.Fprintf(w, "--- %s\n", line); err != nil {
			return err
		}
	}

	return nil
}
