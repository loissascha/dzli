// Package vdf reads the text KeyValues format used by Steam manifests.
package vdf

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

type Object map[string]Value
type Value struct {
	Text   string
	Object Object
}

func (o Object) Get(key string) string   { return o[strings.ToLower(key)].Text }
func (o Object) Child(key string) Object { return o[strings.ToLower(key)].Object }

func Read(path string) (Object, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > 16<<20 {
		return nil, fmt.Errorf("VDF file too large: %s", path)
	}
	return Parse(string(data))
}

func Parse(input string) (Object, error) {
	p := parser{input: strings.TrimPrefix(input, "\ufeff")}
	return p.object(false, 0)
}

type parser struct {
	input string
	pos   int
}

func (p *parser) token() (string, byte, error) {
	for p.pos < len(p.input) {
		if unicode.IsSpace(rune(p.input[p.pos])) {
			p.pos++
			continue
		}
		if strings.HasPrefix(p.input[p.pos:], "//") {
			for p.pos < len(p.input) && p.input[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		break
	}
	if p.pos == len(p.input) {
		return "", 0, nil
	}
	c := p.input[p.pos]
	p.pos++
	if c == '{' || c == '}' {
		return "", c, nil
	}
	if c == '"' {
		var b strings.Builder
		for p.pos < len(p.input) {
			c = p.input[p.pos]
			p.pos++
			if c == '"' {
				return b.String(), 's', nil
			}
			if c == '\\' && p.pos < len(p.input) && (p.input[p.pos] == '\\' || p.input[p.pos] == '"') {
				c = p.input[p.pos]
				p.pos++
			}
			b.WriteByte(c)
		}
		return "", 0, fmt.Errorf("unterminated VDF string")
	}
	start := p.pos - 1
	for p.pos < len(p.input) && !strings.ContainsRune(" \t\r\n{}", rune(p.input[p.pos])) {
		p.pos++
	}
	return p.input[start:p.pos], 's', nil
}

func (p *parser) object(nested bool, depth int) (Object, error) {
	if depth > 64 {
		return nil, fmt.Errorf("VDF nesting too deep")
	}
	out := Object{}
	for {
		key, kind, err := p.token()
		if err != nil {
			return nil, err
		}
		if kind == 0 && !nested || kind == '}' && nested {
			return out, nil
		}
		if kind != 's' {
			return nil, fmt.Errorf("expected VDF key at byte %d", p.pos)
		}
		text, kind, err := p.token()
		if err != nil {
			return nil, err
		}
		v := Value{Text: text}
		switch kind {
		case '{':
			v.Object, err = p.object(true, depth+1)
			if err != nil {
				return nil, err
			}
		case 's':
		default:
			return nil, fmt.Errorf("expected VDF value at byte %d", p.pos)
		}
		key = strings.ToLower(key)
		if _, ok := out[key]; ok {
			return nil, fmt.Errorf("duplicate VDF key %q", key)
		}
		out[key] = v
	}
}
