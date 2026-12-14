package luacats

import (
	"go/parser"
	"testing"
)

func TestGoTypeToLua(t *testing.T) {
	tests := []struct {
		goType string
		want   string
	}{
		{"int", "integer"},
		{"int8", "integer"},
		{"int16", "integer"},
		{"int32", "integer"},
		{"int64", "integer"},
		{"uint", "integer"},
		{"uint8", "integer"},
		{"uint16", "integer"},
		{"uint32", "integer"},
		{"uint64", "integer"},
		{"rune", "integer"},
		{"byte", "integer"},
		{"float32", "number"},
		{"float64", "number"},
		{"bool", "boolean"},
		{"string", "string"},
		{"error", "any"},
		{"Point", "Point"},
		{"[]Point", "Point[]"},
		{"[3]int", "integer[]"},
		{"map[string]int", "table<string,integer>"},
		{"*Point", "Point"},
		{"pkg.Point", "Point"},
		{"interface{}", "any"},
		{"chan int", "any"},
		{"map[string][]*pkg.Point", "table<string,Point[]>"},
		{"func()", "fun()"},
		{"func(string, *Buffer) error", "fun(arg1: string, arg2: Buffer): any"},
		{"func() *Buffer", "fun(): Buffer"},
		{"func(string, ...int) bool", "fun(arg1: string, ...: integer): boolean"},
		{"func() (bool, error)", "fun():(boolean, any)"},
		{"func() (ok bool, err error)", "fun():(ok: boolean, err: any)"},
	}

	for _, test := range tests {
		t.Run(test.goType, func(t *testing.T) {
			expr, err := parser.ParseExpr(test.goType)
			if err != nil {
				t.Fatalf("ParseExpr(%q): %v", test.goType, err)
			}

			if got := (&renderer{ctx: generationContext{}}).goTypeToLua(expr); got != test.want {
				t.Errorf("goTypeToLua(%q) = %q, want %q", test.goType, got, test.want)
			}
		})
	}
}

func TestGoTypeToLuaWithNamespace(t *testing.T) {
	r := &renderer{
		ctx: generationContext{
			namespace: "api",
			types:     map[string]bool{"Client": true},
		},
	}

	tests := []struct {
		goType string
		want   string
	}{
		{"Client", "api.Client"},
		{"[]Client", "api.Client[]"},
		{"func(Client) Client", "fun(arg1: api.Client): api.Client"},
		{"other.Client", "Client"},
	}

	for _, test := range tests {
		t.Run(test.goType, func(t *testing.T) {
			expr, err := parser.ParseExpr(test.goType)
			if err != nil {
				t.Fatalf("ParseExpr(%q): %v", test.goType, err)
			}

			if got := r.goTypeToLua(expr); got != test.want {
				t.Errorf("goTypeToLua(%q) = %q, want %q", test.goType, got, test.want)
			}
		})
	}
}
