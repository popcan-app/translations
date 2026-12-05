package icu

import (
	"fmt"
	"slices"
)

type Class string

const (
	ClassText   Class = "text"
	ClassNumber Class = "number"
	ClassDate   Class = "date"
	ClassSelect Class = "select"
)

type Arg struct {
	Class Class
	Keys  []string
}

type Signature struct {
	Args map[string]Arg
	Tags []string
}

func classOf(t ArgType) Class {
	switch t {
	case TypeNumber, TypePlural, TypeSelectOrdinal:
		return ClassNumber
	case TypeDate, TypeTime:
		return ClassDate
	case TypeSelect:
		return ClassSelect
	default:
		return ClassText
	}
}

func Walk(nodes []Node, fn func(*Node)) {
	for i := range nodes {
		n := &nodes[i]
		fn(n)
		for _, c := range n.Cases {
			Walk(c.Msg, fn)
		}
		Walk(n.Children, fn)
	}
}

func (m *Message) Signature() (Signature, error) {
	sig := Signature{Args: map[string]Arg{}}
	var err error
	Walk(m.Nodes, func(n *Node) {
		switch n.Kind {
		case KindTag:
			sig.Tags = append(sig.Tags, n.Name)
		case KindArg:
			a := Arg{Class: classOf(n.Type)}
			if n.Type == TypeSelect {
				for _, c := range n.Cases {
					if c.Key != "other" {
						a.Keys = append(a.Keys, c.Key)
					}
				}
			}
			prev, ok := sig.Args[n.Name]
			if !ok {
				sig.Args[n.Name] = a
				return
			}
			merged, mergeErr := merge(prev, a)
			if mergeErr != nil && err == nil {
				err = fmt.Errorf("%w: %s", mergeErr, n.Name)
			}
			sig.Args[n.Name] = merged
		default:
		}
	})
	if err != nil {
		return Signature{}, err
	}
	slices.Sort(sig.Tags)
	for name, a := range sig.Args {
		slices.Sort(a.Keys)
		a.Keys = slices.Compact(a.Keys)
		sig.Args[name] = a
	}
	return sig, nil
}

func merge(a, b Arg) (Arg, error) {
	switch {
	case a.Class == ClassText:
		return b, nil
	case b.Class == ClassText:
		return a, nil
	case a.Class != b.Class:
		return a, ErrConflict
	case a.Class == ClassSelect:
		return Arg{Class: ClassSelect, Keys: append(slices.Clone(a.Keys), b.Keys...)}, nil
	default:
		return a, nil
	}
}

func (s Signature) Equal(o Signature) bool {
	if !slices.Equal(s.Tags, o.Tags) || len(s.Args) != len(o.Args) {
		return false
	}
	for name, a := range s.Args {
		b, ok := o.Args[name]
		if !ok || a.Class != b.Class || !slices.Equal(a.Keys, b.Keys) {
			return false
		}
	}
	return true
}

func (m *Message) TopPlural() *Node {
	if len(m.Nodes) == 1 && m.Nodes[0].Kind == KindArg && m.Nodes[0].Type == TypePlural {
		return &m.Nodes[0]
	}
	return nil
}
