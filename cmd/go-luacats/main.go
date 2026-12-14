package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/Shresht7/go-luacats"
)

var version = "0.3.0"

// the main entrypoint of the cli
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// run executes the generation with given args and writes to stdout
// can read from stdin and write to stdout
func run(args []string, stdin io.Reader, stdout io.Writer) error {

	// Require at least one argument
	if len(args) == 0 {
		return fmt.Errorf("%s", getUsage())
	}

	// Show help if requested
	if args[0] == "-h" || args[0] == "--help" {
		return showHelp(stdout)
	}

	// Show version if requested
	if args[0] == "-v" || args[0] == "--version" {
		return showVersion(stdout)
	}

	// Parse command-line arguments
	parsed, err := parseArgs(args)
	if err != nil {
		return err
	}

	// Require at least one positional
	if len(parsed.positionals) == 0 {
		return fmt.Errorf("%s", getUsage())
	}
	// Extract the source file or directory from the args
	source := parsed.positionals[0]

	// Extract target if given
	target := ""
	targetProvided := len(parsed.positionals) > 1
	if targetProvided {
		target = parsed.positionals[1]
		if target == "" {
			return fmt.Errorf("target must not be empty")
		}
	}

	// Handle stdin as source
	if source == "-" {
		if parsed.packageMode {
			return fmt.Errorf("cannot use --package with stdin")
		}
		if len(parsed.selectors) > 0 {
			return fmt.Errorf("cannot use --symbol with stdin")
		}
		if target == "" {
			return generateStdinToWriter(stdin, stdout)
		}
		if err := generateStdinToFile(stdin, target); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "Generated LuaCATS")
		return err
	}

	if parsed.packageMode {
		if !targetProvided {
			return luacats.GeneratePackage(source, parsed.namespace, stdout)
		}
		if err := generatePackageToFile(source, target, parsed.namespace); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "Generated LuaCATS")
		return err
	}

	// If selectors are given, generate selected types only
	if len(parsed.selectors) > 0 {
		if target == "" {
			return generateSelectedTypesToWriter(source, parsed.selectors, stdout)
		}
		if err := generateSelectedTypes(source, target, parsed.selectors); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "Generated LuaCATS")
		return err
	}

	// If only source is given, generate to stdout
	if !targetProvided {
		return generateStdout(source, stdout)
	}

	// Generate LuaCATS files
	if err := generateFile(source, target); err != nil {
		return err
	}

	// Write output message
	_, err = fmt.Fprintln(stdout, "Generated LuaCATS")
	return err
}

type parsedArgs struct {
	positionals []string
	selectors   []string
	packageMode bool
	namespace   *string
}

// parseArgs splits positional arguments from CLI options.
func parseArgs(args []string) (parsedArgs, error) {
	var parsed parsedArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			parsed.positionals = append(parsed.positionals, args[i+1:]...)
			break
		}

		switch {
		case arg == "--package":
			parsed.packageMode = true
		case arg == "--namespace":
			if i+1 >= len(args) || args[i+1] == "" {
				return parsedArgs{}, fmt.Errorf("%s requires a namespace name", arg)
			}
			if parsed.namespace != nil {
				return parsedArgs{}, fmt.Errorf("%s may only be specified once", arg)
			}
			namespace := args[i+1]
			parsed.namespace = &namespace
			i++
		case strings.HasPrefix(arg, "--namespace="):
			_, namespace, _ := strings.Cut(arg, "=")
			if namespace == "" {
				return parsedArgs{}, fmt.Errorf("%s requires a namespace name", arg)
			}
			if parsed.namespace != nil {
				return parsedArgs{}, fmt.Errorf("--namespace may only be specified once")
			}
			parsed.namespace = &namespace
		case arg == "--symbol" || arg == "-symbol" || arg == "-s":
			if i+1 >= len(args) || args[i+1] == "" {
				return parsedArgs{}, fmt.Errorf("%s requires a package.Symbol selector", arg)
			}
			parsed.selectors = append(parsed.selectors, args[i+1])
			i++
		case strings.HasPrefix(arg, "--symbol="),
			strings.HasPrefix(arg, "-symbol="),
			strings.HasPrefix(arg, "-s="):
			_, value, _ := strings.Cut(arg, "=")
			if value == "" {
				return parsedArgs{}, fmt.Errorf("%s requires a package.Symbol selector", arg)
			}
			parsed.selectors = append(parsed.selectors, value)
		default:
			// A lone "-" remains the stdin source. "--" is handled above the switch
			if arg != "-" && strings.HasPrefix(arg, "-") {
				return parsedArgs{}, fmt.Errorf("unknown option %q", arg)
			}
			parsed.positionals = append(parsed.positionals, arg)
		}
	}

	if parsed.namespace != nil && !parsed.packageMode {
		return parsedArgs{}, fmt.Errorf("--namespace requires --package")
	}
	if parsed.packageMode && len(parsed.selectors) > 0 {
		return parsedArgs{}, fmt.Errorf("--package cannot be combined with --symbol")
	}
	return parsed, nil
}

// returns usage string
func getUsage() string {
	return `Usage:
  go-luacats <source> [target]
  go-luacats <module> [target-dir] --symbol package.Symbol ...
  go-luacats <package-dir> [target.lua] --package [--namespace name]`
}

// prints showHelp message to the writer
func showHelp(w io.Writer) error {
	_, err := fmt.Fprintf(w, `%s

Generate LuaCATS definitions from a Go source file or directory.

Use - as source to read Go source from stdin. Useful when combined with go doc -src

With no target, output is written to stdout.
With a target, a source file generates one Lua file; a directory generates one Lua file per eligible Go file.

With --symbol, source is a Go module root. Repeat --symbol to select exported types, functions, constants, or methods.
Selecting a type also includes its exported methods.
Without a target, selected definitions are combined and written to stdout. With a target, one file is written per selected symbol.

With --package, source is a Go package directory. The package is written under its Go package name unless --namespace overrides it.
Without a target, package definitions are written to stdout. With a target, it must be a .lua file.
--package cannot be combined with --symbol.

Examples:
  go-luacats path/to/file.go
  go-luacats path/to/directory/ generated/
  go doc -src os.ReadFile | go-luacats -
  go-luacats path/to/module generated/ --symbol internal/api.Point
  go-luacats path/to/package api.lua --package --namespace api

Caution: Existing output files are overwritten.
`, getUsage())
	return err
}

// prints showVersion info
func showVersion(w io.Writer) error {
	_, err := fmt.Fprintf(w, "go-luacats %s\n", version)
	return err
}
