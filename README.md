# `go-luacats`

[![Go Reference](https://pkg.go.dev/badge/github.com/Shresht7/go-luacats.svg)](https://pkg.go.dev/github.com/Shresht7/go-luacats)
[![Go CI](https://github.com/Shresht7/go-luacats/actions/workflows/go.yml/badge.svg)](https://github.com/Shresht7/go-luacats/actions/workflows/go.yml)

Generate [LuaCATS][LuaCATS] (_Lua Comments and Type System_) docstrings from [Go][Go] code.

Uses Go's built-in `go/parser` and `go/ast` packages to read Go source code and extract type definitions and output formatted LuaCATS definitions.

For a Go source file:

```go
package main

// Adds two numbers
func MyFunc(a, b int) int {
    return a + b
}

// Represents a simple structure
type MyStruct struct {
    X int
    Y string
    Z bool
}

// Does something with the struct
func (m MyStruct) SomeLogic() int {
    // Struct Method Implementation
}
```

generates LuaCATS docstrings:

```lua
--- Adds two numbers
---@param a integer
---@param b integer
---@return integer
function MyFunc(a, b) end

--- Represents a simple structure
---@class MyStruct
---@field X integer
---@field Y string
---@field Z boolean
local MyStruct = {}

--- Does something with the struct
---@return integer
function MyStruct:SomeLogic() end
```

## Supported Declarations and Limitations

Best-effort, syntax-only generation (no type checking or binding-specific modeling).

- Exported functions, methods, types, struct fields, interfaces, and literal constants (including bare `iota`).
- Local embedded structs are flattened recursively (depth-aware): direct names win; same-depth duplicate or field/method conflicts are omitted; cycles are ignored.
- Function types/callbacks and variadic parameters are supported.
- Both `type X Y` and `type X = Y` are emitted as LuaCATS `---@alias` declarations.

**Not supported (for now):** imported/type-resolved embeddings, type parameters/generics, package variables, non-literal constant expressions, embedded-field emission (`Outer.Inner`), and package doc comments.

---

## Installation

Requires Go 1.27.4 or newer.

Install the latest version:

```sh
go install github.com/Shresht7/go-luacats/cmd/go-luacats@latest
```

To run the CLI directly without installing first:

```sh
go run github.com/Shresht7/go-luacats/cmd/go-luacats@latest --help
```

To pin to a specific version, replace `@latest` with the desired version (e.g., `@v1.0.0`)

## Usage

### Command Line

```sh
go-luacats <source> [target]
go-luacats <module> [target-dir] --symbol package.Symbol ...
go-luacats <package-dir> [target.lua] --package [--namespace name]
```

Use `-h` or `--help` for help and `-v` or `--version` for version:

```sh
go-luacats --help
go-luacats --version
```

`source` can be a Go file, a directory, or `-` to read Go source from stdin.

Reading from stdin can be useful with `go doc -src` for an individual declaration. For an entire package, use its source directory.

If no `target` is provided, generated LuaCATS definitions are written to `stdout`. For a directory, the output is combined into one document.

If `target` is provided:
- For a Go file, `target` is the output `.lua` file
- For a directory, `target` is the output directory; one `.lua` file per eligible `.go` source file.

With `--symbol`, `source` is the Go module root. Each selector uses a package
path relative to `source` followed by an exported type,
function, or constant name (e.g., `pkg.Type`), or a method selector
(e.g., `pkg.Type:Method`). Repeat `--symbol` to select multiple symbols. Selecting
a type also includes its exported methods. Without a `target`, selected definitions
are combined into one document and written to `stdout`. With a `target`, the output
directory mirrors the package paths, with one `.lua` file per selected symbol.
`--symbol` can appear before or after positional arguments.

With `--package`, `source` is a Go package directory. The whole package is
generated under one public Lua table, using the Go package name by default.
Pass `--namespace name` to override it. The optional `target` must be a `.lua`
file; omit it to write the package definitions to `stdout`. `--package` cannot
be combined with `--symbol`.

#### Examples

```sh
# Generate one Go file to stdout, or to a Lua file.
go-luacats path/to/file.go
go-luacats path/to/file.go output.lua
```

```sh
# Generate a directory to stdout, or one Lua file per Go source file.
go-luacats path/to/directory/
go-luacats path/to/directory/ generated/
```

```sh
# Select exported symbols from a module; the target directory is optional.
go-luacats path/to/module --symbol internal/action.MyType --symbol internal/action.OtherType
go-luacats path/to/module generated/ --symbol internal/action.MyType --symbol internal/action.OtherType
```

```sh
# Generate one package under a public Lua table; namespace defaults to the Go package name.
go-luacats path/to/package --package
go-luacats path/to/package api.lua --package --namespace myapi
```

```sh
# Generate a single declaration from go doc source.
go doc -src os.ReadFile | go-luacats -
```

To generate a standard-library package by import path, use `go list` to get its source directory:

```sh
go-luacats "$(go list -f '{{.Dir}}' net/http)" --package
```

Directory processing is **non-recursive**. It skips `_test.go` files and files excluded by the build constraints for the configured platform. An explicitly supplied file is processed regardless of those filters.

> [!CAUTION]
> Existing output files are **overwritten**!

---

### Library

```go
package main

import (
    "log"

    "github.com/Shresht7/go-luacats"
)

func main() {
    err := luacats.GenerateFileFromFile("path/to/file.go", "output.lua")
    if err != nil {
        log.Fatal(err)
    }
}
```

Choose the entry point that fits the input:
- `Generate(filename, src, dst)`: parse a single Go source stream (`io.Reader` → `io.Writer`); best for stdin/snippets.
- `GenerateFromFile(source, dst)` / `GenerateFileFromFile(source, target)`: file conveniences.
- `GenerateSymbol(packageDir, symbolName, dst)`: generate a selected exported type/function/constant/method from a package directory (selecting a type includes its exported methods).
- `GeneratePackage(packageDir, namespace, dst)`: generate an entire package under a public Lua table. Pass `nil` for `namespace` to use the Go package name, or pass a string pointer to override it. Lua keywords in the namespace get a trailing `_`; invalid Lua identifiers return an error.

#### Generate LuaCATS for a Go package

`GeneratePackage` takes a filesystem path to the package directory, not a Go import path. It processes eligible package files for the current build platform and writes the generated document to an `io.Writer`. Buffering lets you avoid replacing an output file if package parsing fails:

```go
package main

import (
    "bytes"
    "log"
    "os"

    "github.com/Shresht7/go-luacats"
)

func main() {
    packageDir := "path/to/module/internal/api"
    namespace := "api" // Optional; pass nil to use the Go package name.

    var output bytes.Buffer
    if err := luacats.GeneratePackage(packageDir, &namespace, &output); err != nil {
        log.Fatal(err)
    }
    if err := os.WriteFile("api.lua", output.Bytes(), 0644); err != nil {
        log.Fatal(err)
    }
}
```

---

## License

[MIT License](./LICENSE)

[Go]: https://go.dev/
[LuaCATS]: https://github.com/LuaCATS/
[go-parser]: https://pkg.go.dev/go/parser
[go-ast]: https://pkg.go.dev/go/ast
