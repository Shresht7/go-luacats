package luacats

import "fmt"

// Reserved Keywords in Lua
var luaKeywords = map[string]any{
	"and":      true,
	"or":       true,
	"not":      true,
	"if":       true,
	"else":     true,
	"elseif":   true,
	"in":       true,
	"for":      true,
	"while":    true,
	"repeat":   true,
	"until":    true,
	"function": true,
	"return":   true,
	"then":     true,
	"local":    true,
	"break":    true,
	"do":       true,
	"end":      true,
	"true":     true,
	"false":    true,
	"goto":     true,
	"nil":      true,
}

// Make a valid Lua parameter name
func luaParameterName(name string, used map[string]any) string {

	// If name is a keyword, append _
	candidate := name
	if _, reserved := luaKeywords[candidate]; reserved {
		candidate += "_"
	}

	// If there are more with the same name, add suffix (starting with 2)
	base := candidate
	for suffix := 2; ; suffix++ {
		if _, exists := used[candidate]; !exists {
			used[candidate] = struct{}{}
			return candidate
		}
		candidate = fmt.Sprintf("%s_%d", base, suffix)
	}

}
