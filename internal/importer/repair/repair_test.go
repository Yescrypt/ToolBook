// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package repair

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRepair(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		want     string // compact JSON expected
		wantFix  string // substring of at least one fix message ("" = no fixes)
		wantNone bool
	}{
		{"already valid", `{"a": 1, "b": [true, null]}`, `{"a":1,"b":[true,null]}`, "", true},
		{"bom and crlf", "\ufeff{\"a\":1}\r\n", `{"a":1}`, "byte-order", false},
		{"markdown fence + prose", "Here you go:\n```json\n{\"a\":1}\n```\nHope it helps", `{"a":1}`, "before the JSON", false},
		{"line comment", "{\n // note\n \"a\": 1\n}", `{"a":1}`, "// comment", false},
		{"block comment", `{"a": /* x */ 1}`, `{"a":1}`, "/* */", false},
		{"smart quotes", `{“a”: “b”}`, `{"a":"b"}`, "smart quotes", false},
		{"single quotes", `{'a': 'b'}`, `{"a":"b"}`, "single-quoted", false},
		{"unquoted keys", `{command: "x", risk: "passive"}`, `{"command":"x","risk":"passive"}`, "added quotes around the key", false},
		{"trailing commas", `{"a":[1,2,],}`, `{"a":[1,2]}`, "trailing comma", false},
		{"missing comma between objects", `[{"a":1} {"b":2}]`, `[{"a":1},{"b":2}]`, "missing comma", false},
		{"missing comma between strings", "[\"a\"\n\"b\"]", `["a","b"]`, "missing comma", false},
		{"json lines", "{\"a\":1}\n{\"a\":2}\n", `[{"a":1},{"a":2}]`, "wrapped", false},
		{"missing closers", `{"a":[1,2`, `{"a":[1,2]}`, "missing closing", false},
		{"stray closer", `{"a":1}}`, `{"a":1}`, "stray", false},
		{"object closer inside array", `[{"a":1}}`, `[{"a":1}]`, "", false},
		{"raw newline in string", "{\"a\":\"x\ny\"}", `{"a":"x\ny"}`, "raw line break", false},
		{"unescaped inner quote", `{"command": "echo "hi" there"}`, `{"command":"echo \"hi\" there"}`, "stray", false},
		{"python literals", `{"a": True, "b": False, "c": None}`, `{"a":true,"b":false,"c":null}`, "converted", false},
		{"escapes survive", `{"a":"tab\there A \"q\""}`, "{\"a\":\"tab\\there A \\\"q\\\"\"}", "", true},
		{"key order kept", `{"z":1,"a":2}`, `{"z":1,"a":2}`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Repair(tt.in)
			if err != nil {
				t.Fatalf("Repair error: %v", err)
			}
			if string(res.JSON) != tt.want {
				t.Fatalf("JSON = %s, want %s", res.JSON, tt.want)
			}
			if !json.Valid(res.JSON) {
				t.Fatalf("result is not valid JSON: %s", res.JSON)
			}
			if tt.wantNone && len(res.Fixes) != 0 {
				t.Fatalf("fixes = %v, want none", res.Fixes)
			}
			if tt.wantFix != "" {
				found := false
				for _, f := range res.Fixes {
					if strings.Contains(f.Msg, tt.wantFix) {
						found = true
					}
				}
				if !found {
					t.Fatalf("fixes = %v, want one containing %q", res.Fixes, tt.wantFix)
				}
			}
		})
	}
}

func TestRepairFixPositions(t *testing.T) {
	res, err := Repair("{\n  \"a\": 1,\n  // gone\n  \"b\": 2\n}")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fixes) != 1 || res.Fixes[0].Line != 3 {
		t.Fatalf("fixes = %+v, want one on line 3", res.Fixes)
	}
}

func TestRepairErrors(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"no json", "just some words", "no JSON"},
		{"bare word", `{"a": hello}`, "unexpected word"},
		{"nan", `{"a": NaN}`, "NaN"},
		{"missing colon", `{"a" 1}`, "unterminated"},
		{"unterminated string", `{"a": "x`, "unterminated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Repair(tt.in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestRepairErrorContext(t *testing.T) {
	_, err := Repair("{\n \"a\": 1,\n \"b\": hello\n}")
	var e *Error
	if err == nil {
		t.Fatal("expected error")
	}
	e, _ = err.(*Error)
	if e == nil || e.Line != 3 || !strings.Contains(e.Context, "^") {
		t.Fatalf("error = %#v, want line 3 with a ^ marker", err)
	}
}

func TestRepairLimits(t *testing.T) {
	if _, err := Repair(strings.Repeat("a", MaxInput+1)); err == nil {
		t.Fatal("oversized input accepted")
	}
	deep := strings.Repeat("[", MaxDepth+5) + strings.Repeat("]", MaxDepth+5)
	if _, err := Repair(deep + " x"); err == nil || !strings.Contains(err.Error(), "deeper") {
		t.Fatalf("deep nesting: err = %v", err)
	}
	var b strings.Builder
	b.WriteString("[")
	for i := 0; i < 60; i++ {
		b.WriteString("{a:1},")
	}
	b.WriteString("]")
	if _, err := Repair(b.String()); err == nil || !strings.Contains(err.Error(), "too broken") {
		t.Fatalf("too many fixes: err = %v", err)
	}
}
