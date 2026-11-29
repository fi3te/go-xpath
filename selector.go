package xpath

import "strings"

// step is a single location step of an XPath expression.
type step struct {
	sel        selector
	positional positional // positional predicate; zero value = none
	descendant bool       // true when reached via "//"
}

// positional captures a step's positional predicate, if any: either an exact
// 1-based index n ("[3]") or the last matching node ("[last()]").
type positional struct {
	n    int  // 1-based index; 0 when not an explicit index
	last bool // true for "[last()]"
}

// isSet reports whether a positional predicate is set at all.
func (p positional) isSet() bool {
	return p.last || p.n > 0
}

// selector describes the node-test constraints of a location step.
type selector struct {
	element    string // empty = any element
	id         string
	classes    []string
	attributes []attrSelector
	text       bool // true selects text nodes instead of applying element criteria
}

// attrOp enumerates the comparison operations an attribute predicate can apply
// to an attribute value. attrOpEquals is the zero value so that an attribute
// selector constructed without an explicit op means equality.
type attrOp uint8

const (
	// attrOpEquals selects nodes whose attribute value equals the given value
	// ("[@attr='value']").
	attrOpEquals attrOp = iota
	// attrOpExists selects nodes that carry the attribute ("[@attr]").
	attrOpExists
	// attrOpNotEquals selects nodes whose attribute value differs from the
	// given value ("[@attr!='value']").
	attrOpNotEquals
	// attrOpContains selects nodes whose attribute value contains the given
	// substring ("[contains(@attr,'value')]").
	attrOpContains
	// attrOpStartsWith selects nodes whose attribute value starts with the
	// given substring ("[starts-with(@attr,'value')]").
	attrOpStartsWith
	// attrOpEndsWith selects nodes whose attribute value ends with the given
	// substring ("[ends-with(@attr,'value')]").
	attrOpEndsWith
)

type attrSelector struct {
	name   string
	value  string
	op     attrOp
	negate bool // when true, the whole attribute comparison is negated
}

// matches reports whether the node satisfies all constraints of the selector.
// It operates purely on the Node interface, so the matching logic is
// independent of any concrete document representation.
func (s selector) matches(n Node) bool {
	if s.text {
		return n.NodeKind() == TextNode
	}
	if n.NodeKind() != ElementNode {
		return false
	}
	if s.element != "" && n.ElementName() != s.element {
		return false
	}
	if s.id != "" && !matchesId(n, s.id) {
		return false
	}
	for _, class := range s.classes {
		if !hasClass(n, class) {
			return false
		}
	}
	for _, a := range s.attributes {
		if !hasAttribute(n, a) {
			return false
		}
	}
	return true
}

func matchesId(n Node, id string) bool {
	v, ok := n.Attribute("id")
	return ok && v == id
}

func hasClass(n Node, class string) bool {
	v, ok := n.Attribute("class")
	if !ok {
		return false
	}
	for _, c := range strings.Fields(v) {
		if c == class {
			return true
		}
	}
	return false
}

func hasAttribute(n Node, a attrSelector) bool {
	v, ok := n.Attribute(a.name)
	match := false
	switch a.op {
	case attrOpExists:
		match = ok
	case attrOpEquals:
		match = ok && v == a.value
	case attrOpNotEquals:
		match = ok && v != a.value
	case attrOpContains:
		match = ok && strings.Contains(v, a.value)
	case attrOpStartsWith:
		match = ok && strings.HasPrefix(v, a.value)
	case attrOpEndsWith:
		match = ok && strings.HasSuffix(v, a.value)
	}
	if a.negate {
		return !match
	}
	return match
}
