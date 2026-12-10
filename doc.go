// Package luacats generates LuaCATS definitions from Go source code.
//
// It supports exported functions and methods, structs and their exported fields,
// interfaces and their directly declared exported methods, and other type declarations.
//
// Use Generate for reader-to-writer generation,
// GenerateFromFile for file-to-writer generation,
// GenerateFileFromFile for file-to-file generation,
// and GenerateSymbol to generate a selected symbol from a package.
package luacats
