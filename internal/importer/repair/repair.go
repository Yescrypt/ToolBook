// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package repair is a tolerant JSON parser for the bulk-import flow (SPEC
// §14.1.2): it reads JSON that humans or AIs got slightly wrong (comments,
// smart quotes, trailing/missing commas, unbalanced brackets, markdown
// fences, JSON Lines …), records every fix it made with its line:column,
// and returns clean, re-parseable JSON. It only repairs syntax — it never
// guesses meaning — and never evaluates anything.
package repair

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// MaxInput is the largest text Repair accepts (SPEC §14.1.1).
	MaxInput = 5 << 20
	// MaxDepth bounds nesting so hostile input can't blow the stack.
	MaxDepth = 64
	// MaxFixes: past this the input is too broken to guess at (SPEC §14.1.2).
	MaxFixes = 50
)

// Fix is one syntax repair, with where it happened.
type Fix struct {
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Msg  string `json:"msg"`
}

// Error points at the spot the parser gave up on.
type Error struct {
	Line, Col int
	Msg       string
	Context   string // up to 3 lines around the error with a ^ marker
}

func (e *Error) Error() string { return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg) }

// Result is what Repair returns.
type Result struct {
	// JSON is compact, valid JSON ready for json.Unmarshal.
	JSON  []byte
	Fixes []Fix
}

// Repair parses text tolerantly. If text is already valid JSON it is
// returned unchanged apart from whitespace normalization and Fixes is empty.
func Repair(text string) (*Result, error) {
	if len(text) > MaxInput {
		return nil, &Error{Line: 1, Col: 1, Msg: "input is larger than 5 MB"}
	}
	p := &parser{}
	src := text
	if strings.HasPrefix(src, "\ufeff") {
		src = strings.TrimPrefix(src, "\ufeff")
		p.src = src
		p.fix(0, "removed the byte-order mark (BOM)")
	}
	if strings.Contains(src, "\r") {
		src = strings.ReplaceAll(src, "\r\n", "\n")
		src = strings.ReplaceAll(src, "\r", "\n")
		p.src = src
		p.fix(0, `normalized \r\n line endings to \n`)
	}
	p.src = src

	if json.Valid([]byte(src)) {
		var buf bytes.Buffer
		if err := json.Compact(&buf, []byte(src)); err != nil {
			return nil, &Error{Line: 1, Col: 1, Msg: err.Error()}
		}
		return &Result{JSON: buf.Bytes(), Fixes: p.fixes}, nil
	}

	start := p.findStart()
	if start < 0 {
		return nil, p.errAt(0, "no JSON object or array found")
	}
	if start > 0 {
		p.fix(0, "removed text before the JSON (e.g. an AI reply or markdown fence)")
	}
	p.pos = start

	var values []any
	for {
		p.skipSpace()
		if p.eof() {
			break
		}
		c := p.peek()
		if c == '}' || c == ']' {
			p.fix(p.pos, fmt.Sprintf("removed a stray %q", c))
			p.pos++
			continue
		}
		if c != '{' && c != '[' {
			// Trailing prose / closing markdown fence after the JSON.
			p.fix(p.pos, "removed text after the JSON")
			break
		}
		v, err := p.parseValue(0)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	if len(values) == 0 {
		return nil, p.errAt(start, "no JSON value found")
	}
	root := values[0]
	if len(values) > 1 {
		p.fix(start, "wrapped several top-level objects into one array (JSON Lines / missing array)")
		root = values
	}
	if len(p.fixes) > MaxFixes {
		return nil, p.errAt(start, fmt.Sprintf("more than %d fixes needed — too broken to repair automatically", MaxFixes))
	}
	out, err := json.Marshal(root)
	if err != nil {
		return nil, p.errAt(start, "could not serialize the repaired value: "+err.Error())
	}
	if !json.Valid(out) { // belt and braces (SPEC §14.1.2)
		return nil, p.errAt(start, "repair produced invalid JSON")
	}
	return &Result{JSON: out, Fixes: p.fixes}, nil
}

type parser struct {
	src   string
	pos   int
	fixes []Fix
}

func (p *parser) eof() bool  { return p.pos >= len(p.src) }
func (p *parser) peek() byte { return p.src[p.pos] }

func (p *parser) lineCol(pos int) (int, int) {
	if pos > len(p.src) {
		pos = len(p.src)
	}
	line, col := 1, 1
	for i := 0; i < pos; {
		r, n := utf8.DecodeRuneInString(p.src[i:])
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		i += n
	}
	return line, col
}

func (p *parser) fix(pos int, msg string) {
	l, c := p.lineCol(pos)
	p.fixes = append(p.fixes, Fix{Line: l, Col: c, Msg: msg})
}

func (p *parser) errAt(pos int, msg string) *Error {
	l, c := p.lineCol(pos)
	lines := strings.Split(p.src, "\n")
	lo, hi := l-2, l+1
	if lo < 0 {
		lo = 0
	}
	if hi > len(lines) {
		hi = len(lines)
	}
	var b strings.Builder
	for i := lo; i < hi; i++ {
		fmt.Fprintf(&b, "%4d | %s\n", i+1, lines[i])
		if i == l-1 {
			b.WriteString("     | " + strings.Repeat(" ", c-1) + "^\n")
		}
	}
	return &Error{Line: l, Col: c, Msg: msg, Context: b.String()}
}

// findStart locates the first '{' or '[' that begins the payload, skipping
// anything before it (markdown fences, "Here is the JSON:" …).
func (p *parser) findStart() int {
	for i := 0; i < len(p.src); i++ {
		if p.src[i] == '{' || p.src[i] == '[' {
			return i
		}
	}
	return -1
}

// skipSpace skips whitespace and // and /* */ comments (recording a fix).
func (p *parser) skipSpace() {
	for !p.eof() {
		c := p.peek()
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			p.pos++
		case c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '/':
			p.fix(p.pos, "removed a // comment")
			for !p.eof() && p.peek() != '\n' {
				p.pos++
			}
		case c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '*':
			p.fix(p.pos, "removed a /* */ comment")
			end := strings.Index(p.src[p.pos+2:], "*/")
			if end < 0 {
				p.pos = len(p.src)
			} else {
				p.pos += end + 4
			}
		default:
			return
		}
	}
}

func (p *parser) parseValue(depth int) (any, error) {
	if depth > MaxDepth {
		return nil, p.errAt(p.pos, fmt.Sprintf("nesting deeper than %d levels", MaxDepth))
	}
	p.skipSpace()
	if p.eof() {
		return nil, p.errAt(p.pos, "unexpected end of input, expected a value")
	}
	c := p.peek()
	switch {
	case c == '{':
		return p.parseObject(depth)
	case c == '[':
		return p.parseArray(depth)
	case isQuote(c) || p.atSmartQuote():
		return p.parseString()
	case c == '-' || (c >= '0' && c <= '9'):
		return p.parseNumber()
	default:
		return p.parseWord()
	}
}

func isQuote(c byte) bool { return c == '"' || c == '\'' }

func (p *parser) atSmartQuote() bool {
	r, _ := utf8.DecodeRuneInString(p.src[p.pos:])
	return strings.ContainsRune("“”„‘’", r)
}

func (p *parser) parseObject(depth int) (any, error) {
	p.pos++
	obj := map[string]any{}
	var order []string
	for {
		p.skipSpace()
		if p.eof() {
			p.fix(p.pos, "added the missing closing }")
			break
		}
		c := p.peek()
		if c == '}' {
			p.pos++
			break
		}
		if c == ']' { // an array closer inside an object: the } is missing
			p.fix(p.pos, "added the missing closing } before ]")
			break
		}
		if c == ',' {
			p.fix(p.pos, "removed a stray comma")
			p.pos++
			continue
		}
		key, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.eof() || p.peek() != ':' {
			return nil, p.errAt(p.pos, fmt.Sprintf("expected ':' after the key %q", key))
		}
		p.pos++
		val, err := p.parseValue(depth + 1)
		if err != nil {
			return nil, err
		}
		if _, dup := obj[key]; !dup {
			order = append(order, key)
		}
		obj[key] = val
		p.skipSpace()
		if p.eof() {
			continue
		}
		switch p.peek() {
		case ',':
			p.pos++
			p.skipSpace()
			if !p.eof() && p.peek() == '}' {
				p.fix(p.pos, "removed a trailing comma")
			}
		case '}', ']':
		default:
			p.fix(p.pos, "added a missing comma")
		}
	}
	return orderedObject{keys: order, vals: obj}, nil
}

func (p *parser) parseArray(depth int) (any, error) {
	p.pos++
	arr := []any{}
	for {
		p.skipSpace()
		if p.eof() {
			p.fix(p.pos, "added the missing closing ]")
			break
		}
		c := p.peek()
		if c == ']' {
			p.pos++
			break
		}
		if c == '}' { // an object closer inside an array: the ] is missing
			p.fix(p.pos, "added the missing closing ] before }")
			break
		}
		if c == ',' {
			p.fix(p.pos, "removed a stray comma")
			p.pos++
			continue
		}
		val, err := p.parseValue(depth + 1)
		if err != nil {
			return nil, err
		}
		arr = append(arr, val)
		p.skipSpace()
		if p.eof() {
			continue
		}
		switch p.peek() {
		case ',':
			p.pos++
			p.skipSpace()
			if !p.eof() && p.peek() == ']' {
				p.fix(p.pos, "removed a trailing comma")
			}
		case ']', '}':
		default:
			p.fix(p.pos, "added a missing comma")
		}
	}
	return arr, nil
}

func (p *parser) parseKey() (string, error) {
	if isQuote(p.peek()) || p.atSmartQuote() {
		v, err := p.parseString()
		if err != nil {
			return "", err
		}
		return v.(string), nil
	}
	start := p.pos
	for !p.eof() {
		c := p.peek()
		if c == '_' || c == '$' || c == '-' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			p.pos++
			continue
		}
		break
	}
	if p.pos == start {
		return "", p.errAt(p.pos, "expected a key")
	}
	p.fix(start, "added quotes around the key "+p.src[start:p.pos])
	return p.src[start:p.pos], nil
}

// parseString reads a string delimited by " ' or smart quotes, fixing raw
// newlines/tabs and unescaped inner double quotes.
func (p *parser) parseString() (any, error) {
	startPos := p.pos
	r, n := utf8.DecodeRuneInString(p.src[p.pos:])
	open := r
	p.pos += n
	if open == '\'' {
		p.fix(startPos, "converted a single-quoted string to double quotes")
	} else if open != '"' {
		p.fix(startPos, "replaced smart quotes with plain quotes")
	}
	closers := map[rune]string{'"': `"`, '\'': `'`, '“': "”\"", '”': "”\"", '„': "”“\"", '‘': "’'", '’': "’'"}[open]
	var b strings.Builder
	for {
		if p.eof() {
			return nil, p.errAt(startPos, "unterminated string")
		}
		r, n = utf8.DecodeRuneInString(p.src[p.pos:])
		switch {
		case r == '\\':
			if p.pos+1 >= len(p.src) {
				return nil, p.errAt(startPos, "unterminated string")
			}
			next := p.src[p.pos+1]
			switch next {
			case '"', '\\', '/':
				b.WriteByte(next)
			case '\'':
				b.WriteByte('\'')
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'u':
				if p.pos+6 <= len(p.src) {
					var code rune
					if _, err := fmt.Sscanf(p.src[p.pos+2:p.pos+6], "%04x", &code); err == nil {
						b.WriteRune(code)
						p.pos += 6
						continue
					}
				}
				b.WriteString(`\u`)
			default:
				b.WriteByte('\\')
				b.WriteByte(next)
			}
			p.pos += 2
		case strings.ContainsRune(closers, r):
			if p.endsString(p.pos + n) {
				p.pos += n
				return b.String(), nil
			}
			if open == '"' || open == '\'' {
				p.fix(p.pos, `escaped a stray `+string(r)+` inside a string`)
			}
			b.WriteRune(r)
			p.pos += n
		case r == '\n':
			p.fix(p.pos, `replaced a raw line break inside a string with \n`)
			b.WriteByte('\n')
			p.pos += n
		case r == '\t':
			p.fix(p.pos, `replaced a raw tab inside a string with \t`)
			b.WriteByte('\t')
			p.pos += n
		case r < 0x20:
			p.fix(p.pos, "removed a control character inside a string")
			p.pos += n
		default:
			b.WriteRune(r)
			p.pos += n
		}
	}
}

// endsString decides whether a quote at pos-1 really closes the string: a
// real closing quote is followed (after spaces) by , : } ] or the end. A
// quote followed by anything else is a literal inside the text.
func (p *parser) endsString(after int) bool {
	i := after
	for i < len(p.src) && (p.src[i] == ' ' || p.src[i] == '\t' || p.src[i] == '\n') {
		i++
	}
	if i >= len(p.src) {
		return true
	}
	switch p.src[i] {
	case ',', ':', '}', ']':
		return true
	case '/':
		return i+1 < len(p.src) && (p.src[i+1] == '/' || p.src[i+1] == '*')
	case '"', '\'':
		// "a" "b" — a missing comma between two strings.
		return true
	}
	r, _ := utf8.DecodeRuneInString(p.src[i:])
	return strings.ContainsRune("“”„‘’", r) && i > after
}

func (p *parser) parseNumber() (any, error) {
	start := p.pos
	for !p.eof() {
		c := p.peek()
		if (c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.' || c == 'e' || c == 'E' {
			p.pos++
			continue
		}
		break
	}
	tok := p.src[start:p.pos]
	num := json.Number(tok)
	if _, err := num.Float64(); err != nil {
		return nil, p.errAt(start, "invalid number "+tok)
	}
	return num, nil
}

func (p *parser) parseWord() (any, error) {
	start := p.pos
	for !p.eof() {
		c := p.peek()
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' {
			p.pos++
			continue
		}
		break
	}
	w := p.src[start:p.pos]
	switch w {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	case "True", "False":
		p.fix(start, "converted "+w+" to "+strings.ToLower(w))
		return w == "True", nil
	case "None":
		p.fix(start, "converted None to null")
		return nil, nil
	case "NaN", "Infinity", "undefined":
		return nil, p.errAt(start, w+" is not valid JSON and cannot be repaired")
	}
	if w == "" {
		return nil, p.errAt(start, fmt.Sprintf("unexpected character %q", p.peek()))
	}
	return nil, p.errAt(start, fmt.Sprintf("unexpected word %q (a string needs quotes)", w))
}

// orderedObject marshals with the keys in the order they appeared.
type orderedObject struct {
	keys []string
	vals map[string]any
}

func (o orderedObject) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		vb, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, err
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
