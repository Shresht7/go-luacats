// Package luacats generates LuaCATS definitions from Go source code.
//
// It supports exported functions and methods, structs and their exported fields,
// interfaces and their directly declared exported methods, other type declarations,
// and supported constant literals, including bare iota values.
//
// Use Generate for reader-to-writer generation,
// GenerateFromFile for file-to-writer generation,
// GenerateFileFromFile for file-to-file generation,
// and GenerateSymbol to generate a selected symbol from a package.
package luacats
