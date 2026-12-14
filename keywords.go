package luacats

import "fmt"

// Reserved Keywords in Lua
var luaKeywords = map[string]struct{}{
	"and":      {},
	"break":    {},
	"do":       {},
	"else":     {},
	"elseif":   {},
	"end":      {},
	"false":    {},
	"for":      {},
	"function": {},
	"goto":     {},
	"if":       {},
	"in":       {},
	"local":    {},
	"nil":      {},
	"not":      {},
	"or":       {},
	"repeat":   {},
	"return":   {},
	"then":     {},
	"true":     {},
	"until":    {},
	"while":    {},
}

// luaIdentifierName returns a valid, unique Lua identifier.
func luaIdentifierName(name string, used map[string]struct{}) string {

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
