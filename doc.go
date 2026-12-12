// Package luacats generates LuaCATS definitions from Go source code.
//
// It supports exported functions, methods, structs, interfaces, other type
// declarations, literal constants (including bare iota), function types/callbacks,
// variadic parameters, and recursive promotion of local embedded struct members
// (with Go-like shadowing/ambiguity rules).
//
// Use Generate for reader-to-writer generation, GenerateFromFile or
// GenerateFileFromFile for file-based generation, and GenerateSymbol to generate
// a selected symbol (type, function, constant, or method) from a package.
//
// It is a best-effort, syntax-only generator
package luacats
