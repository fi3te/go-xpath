package xpath

import (
	"iter"
	"strings"

	"golang.org/x/net/html"
)

// NodeKind enumerates the node kinds the library distinguishes, mirroring the
// XPath 1.0 node types. Not every kind is selectable yet – element and text are
// today – but the enumeration is the stable vocabulary the whole matching logic
// uses, so new node tests (comment(), processing-instruction(), attribute
// axes, ...) extend it without touching the Node interface.
type NodeKind string

const (
	// RootNode is the document (root) node.
	RootNode NodeKind = "root"
	// ElementNode is an element node.
	ElementNode NodeKind = "element"
	// TextNode is a text node.
	TextNode NodeKind = "text"
	// AttrNode is an attribute node.
	AttrNode NodeKind = "attribute"
	// NamespaceNode is a namespace node.
	NamespaceNode NodeKind = "namespace"
	// CommentNode is a comment node.
	CommentNode NodeKind = "comment"
	// PINode is a processing-instruction node.
	PINode NodeKind = "processing-instruction"
)

// Node is the document-node abstraction the library operates on. The traversal
// and matching logic depend only on this interface, never on a concrete DOM
// type, so FindNodes and FindFirstNode accept any implementation of it.
//
// ChildNodes and Descendants return range-over-func iterators that yield Node
// values, so traversing a document never materializes a whole sibling list.
// Implementations backed by a single pointer (such as HTMLNode) are kept in
// place inside the Node interface when boxed, so no per-node heap allocation
// is introduced by the abstraction.
type Node interface {
	// ChildNodes returns an iterator over the direct child nodes in order.
	ChildNodes() iter.Seq[Node]
	// Descendants returns an iterator over all descendants at any depth, in
	// document (pre-)order.
	Descendants() iter.Seq[Node]
	// NodeKind reports the kind of the node (element, text, attribute, ...).
	NodeKind() NodeKind
	// ElementName returns the node's name: the tag name of an element, the
	// attribute name of an attribute node, or the target of a
	// processing-instruction. It is empty for text, comment and root nodes.
	ElementName() string
	// Attribute returns the value of the named attribute and whether it is set.
	Attribute(name string) (string, bool)
	// TextContent returns the text content of the node: the literal text for a
	// text node, and the concatenation of all descendant text for an element or
	// the root node. It is empty for comments and processing-instructions.
	TextContent() string
	// IsNil reports whether the underlying document node is nil. Implementations
	// backed by a pointer should return true whenever that pointer is nil; this
	// lets FindNodes/FindFirstNode reject an empty node without the library
	// needing to know the concrete type.
	IsNil() bool
}

// HTMLNode adapts an *html.Node to the Node interface. It is a value type
// holding a single pointer, so boxing it into a Node never allocates.
type HTMLNode struct {
	N *html.Node
}

// IsNil reports whether the wrapped *html.Node is nil.
func (n HTMLNode) IsNil() bool {
	return n.N == nil
}

// NodeKind maps the wrapped *html.Node to a NodeKind.
func (n HTMLNode) NodeKind() NodeKind {
	switch n.N.Type {
	case html.DocumentNode:
		return RootNode
	case html.ElementNode:
		return ElementNode
	case html.TextNode:
		return TextNode
	case html.CommentNode:
		return CommentNode
	case html.DoctypeNode:
		return RootNode
	case html.RawNode:
		// Raw, unparsed markup is textual in nature.
		return TextNode
	default:
		// Unknown/other types (e.g. html.ErrorNode) are not selectable and map to
		// an empty kind that never matches a node test.
		return NodeKind("")
	}
}

// TextContent returns the node's text content: the literal text of a text node,
// or the concatenation of all descendant text for an element or the document
// root. It is empty for comments and processing-instructions.
func (n HTMLNode) TextContent() string {
	if n.N.Type == html.TextNode {
		return n.N.Data
	}
	var sb strings.Builder
	for c := range n.N.Descendants() {
		if c.Type == html.TextNode {
			sb.WriteString(c.Data)
		}
	}
	return sb.String()
}

func (n HTMLNode) ChildNodes() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := range n.N.ChildNodes() {
			if !yield(HTMLNode{N: c}) {
				return
			}
		}
	}
}

func (n HTMLNode) Descendants() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for d := range n.N.Descendants() {
			if !yield(HTMLNode{N: d}) {
				return
			}
		}
	}
}

// ElementName returns the node's name: the tag name for an element, and empty
// for every other node kind (text, comment, root).
func (n HTMLNode) ElementName() string {
	if n.N.Type != html.ElementNode {
		return ""
	}
	return n.N.Data
}

func (n HTMLNode) Attribute(name string) (string, bool) {
	for _, a := range n.N.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}
