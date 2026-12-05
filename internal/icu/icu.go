package icu

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	MaxLen   = 4096
	MaxDepth = 8
)

type Kind int

const (
	KindText Kind = iota
	KindArg
	KindPound
	KindTag
)

type ArgType string

const (
	TypeNone          ArgType = ""
	TypeNumber        ArgType = "number"
	TypeDate          ArgType = "date"
	TypeTime          ArgType = "time"
	TypePlural        ArgType = "plural"
	TypeSelectOrdinal ArgType = "selectordinal"
	TypeSelect        ArgType = "select"
)

type Node struct {
	Kind     Kind
	Text     string
	Name     string
	Type     ArgType
	Style    string
	Cases    []Case
	Children []Node
}

type Case struct {
	Key string
	Msg []Node
}

type Message struct {
	Nodes []Node
}

var (
	ErrTooLong  = errors.New("message too long")
	ErrTooDeep  = errors.New("message nested too deep")
	ErrSyntax   = errors.New("syntax error")
	ErrConflict = errors.New("argument used with conflicting types")
)

var styles = map[ArgType][]string{
	TypeNumber: {"integer", "percent"},
	TypeDate:   {"short", "medium", "long", "full"},
	TypeTime:   {"short", "medium", "long", "full"},
}

type parser struct {
	s   string
	pos int
}

func Parse(s string) (*Message, error) {
	if len(s) > MaxLen {
		return nil, ErrTooLong
	}
	p := &parser{s: s}
	nodes, err := p.message(0, false, "")
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.s) {
		return nil, p.errf("unexpected %q", p.s[p.pos])
	}
	return &Message{Nodes: nodes}, nil
}

func (p *parser) errf(format string, args ...any) error {
	return fmt.Errorf("%w at byte %d: %s", ErrSyntax, p.pos, fmt.Sprintf(format, args...))
}

func (p *parser) message(depth int, inPlural bool, closeTag string) ([]Node, error) {
	if depth > MaxDepth {
		return nil, ErrTooDeep
	}
	var nodes []Node
	var text strings.Builder
	flush := func() {
		if text.Len() > 0 {
			nodes = append(nodes, Node{Kind: KindText, Text: text.String()})
			text.Reset()
		}
	}
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == '}':
			if closeTag != "" {
				return nil, p.errf("tag <%s> not closed", closeTag)
			}
			flush()
			return nodes, nil
		case c == '{':
			flush()
			n, err := p.argument(depth+1, inPlural)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, n)
		case c == '#' && inPlural:
			flush()
			nodes = append(nodes, Node{Kind: KindPound})
			p.pos++
		case c == '\'':
			if err := p.apostrophe(&text); err != nil {
				return nil, err
			}
		case c == '<' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '/':
			if closeTag == "" {
				return nil, p.errf("closing tag without an opening tag")
			}
			p.pos += 2
			name := p.ident(isTagStart, isIdentChar)
			if name != closeTag || !p.eat('>') {
				return nil, p.errf("expected </%s>", closeTag)
			}
			flush()
			return nodes, nil
		case c == '<' && p.pos+1 < len(p.s) && isTagStart(p.s[p.pos+1]):
			flush()
			p.pos++
			name := p.ident(isTagStart, isIdentChar)
			if !p.eat('>') {
				return nil, p.errf("tag <%s> must have no attributes and not self-close", name)
			}
			children, err := p.message(depth+1, inPlural, name)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, Node{Kind: KindTag, Name: name, Children: children})
		default:
			text.WriteByte(c)
			p.pos++
		}
	}
	if closeTag != "" {
		return nil, p.errf("tag <%s> not closed", closeTag)
	}
	flush()
	return nodes, nil
}

func (p *parser) apostrophe(text *strings.Builder) error {
	if p.pos+1 >= len(p.s) {
		text.WriteByte('\'')
		p.pos++
		return nil
	}
	next := p.s[p.pos+1]
	if next == '\'' {
		text.WriteByte('\'')
		p.pos += 2
		return nil
	}
	if !strings.ContainsRune("{}#<>|", rune(next)) {
		text.WriteByte('\'')
		p.pos++
		return nil
	}
	p.pos++
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '\'' {
			if p.pos+1 < len(p.s) && p.s[p.pos+1] == '\'' {
				text.WriteByte('\'')
				p.pos += 2
				continue
			}
			p.pos++
			return nil
		}
		text.WriteByte(c)
		p.pos++
	}
	return p.errf("unterminated quote")
}

func (p *parser) argument(depth int, inPlural bool) (Node, error) {
	if depth > MaxDepth {
		return Node{}, ErrTooDeep
	}
	p.pos++
	p.space()
	name := p.ident(isArgStart, isArgChar)
	if name == "" {
		return Node{}, p.errf("expected an argument name")
	}
	p.space()
	n := Node{Kind: KindArg, Name: name}
	if p.eat('}') {
		return n, nil
	}
	if !p.eat(',') {
		return Node{}, p.errf("expected , or } after %s", name)
	}
	p.space()
	typ := ArgType(p.ident(isLower, isLower))
	p.space()
	n.Type = typ
	switch typ {
	case TypeNumber, TypeDate, TypeTime:
		if p.eat('}') {
			return n, nil
		}
		if !p.eat(',') {
			return Node{}, p.errf("expected , or } after %s", typ)
		}
		p.space()
		n.Style = p.ident(isLower, isLower)
		if !slices.Contains(styles[typ], n.Style) {
			return Node{}, p.errf("unsupported %s style %q", typ, n.Style)
		}
		p.space()
		if !p.eat('}') {
			return Node{}, p.errf("expected }")
		}
		return n, nil
	case TypePlural, TypeSelectOrdinal, TypeSelect:
		if !p.eat(',') {
			return Node{}, p.errf("expected , after %s", typ)
		}
		cases, err := p.cases(depth, typ, inPlural)
		if err != nil {
			return Node{}, err
		}
		n.Cases = cases
		return n, nil
	default:
		return Node{}, p.errf("unsupported argument type %q", typ)
	}
}

func (p *parser) cases(depth int, typ ArgType, inPlural bool) ([]Case, error) {
	var cases []Case
	seen := map[string]bool{}
	for {
		p.space()
		if p.eat('}') {
			break
		}
		var key string
		switch {
		case typ == TypeSelect:
			key = p.ident(isArgChar, isSelectChar)
		case p.eat('='):
			digits := p.ident(isDigit, isDigit)
			if digits == "" || len(digits) > 9 {
				return nil, p.errf("expected digits after =")
			}
			key = "=" + digits
		default:
			key = p.ident(isLower, isLower)
		}
		if key == "" {
			if strings.HasPrefix(p.s[p.pos:], "offset:") {
				return nil, p.errf("offset is not supported")
			}
			return nil, p.errf("expected a case key")
		}
		if typ != TypeSelect && !strings.HasPrefix(key, "=") && !slices.Contains(PluralCategories, key) {
			return nil, p.errf("unknown plural category %q", key)
		}
		if seen[key] {
			return nil, p.errf("duplicate case %q", key)
		}
		seen[key] = true
		p.space()
		if !p.eat('{') {
			return nil, p.errf("expected { after case %q", key)
		}
		msg, err := p.message(depth+1, typ != TypeSelect || inPlural, "")
		if err != nil {
			return nil, err
		}
		if !p.eat('}') {
			return nil, p.errf("case %q not closed", key)
		}
		cases = append(cases, Case{Key: key, Msg: msg})
	}
	if !seen["other"] {
		return nil, p.errf("missing other case")
	}
	return cases, nil
}

var PluralCategories = []string{"zero", "one", "two", "few", "many", "other"}

func (p *parser) eat(c byte) bool {
	if p.pos < len(p.s) && p.s[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func (p *parser) space() {
	for p.pos < len(p.s) && strings.IndexByte(" \t\n\r", p.s[p.pos]) >= 0 {
		p.pos++
	}
}

func (p *parser) ident(start, rest func(byte) bool) string {
	b := p.pos
	if p.pos < len(p.s) && start(p.s[p.pos]) {
		p.pos++
		for p.pos < len(p.s) && rest(p.s[p.pos]) {
			p.pos++
		}
	}
	return p.s[b:p.pos]
}

func isLower(c byte) bool      { return c >= 'a' && c <= 'z' }
func isUpper(c byte) bool      { return c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isTagStart(c byte) bool   { return isLower(c) }
func isIdentChar(c byte) bool  { return isLower(c) || isUpper(c) || isDigit(c) }
func isArgStart(c byte) bool   { return isLower(c) || isUpper(c) || c == '_' }
func isArgChar(c byte) bool    { return isIdentChar(c) || c == '_' }
func isSelectChar(c byte) bool { return isArgChar(c) || c == '-' }
