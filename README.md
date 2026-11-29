# go-xpath

A small, dependency-light **subset of the [XPath 1.0](https://www.w3.org/TR/1999/REC-xpath-19991116/)** expression language for Go. It evaluates compact XPath-like expressions against tree-shaped document models that implement the [`Node` interface](#api) and returns the matching nodes.

go-xpath is **independent of any concrete DOM type**: it operates purely on `Node`, so it works with any tree structure you adapt to it. A ready-made adapter for [`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html) is included via `HTMLNode` (see [Quick Start](#quick-start)), and you can plug in your own `Node` implementation for any other document model.

> **Not a full XPath engine.** go-xpath implements a practical subset covering the most common DOM queries. It does **not** aim for full XPath 1.0 conformance. The [Supported subset](#supported-subset) section states exactly what works, so you can judge up front whether it fits your needs.

## Features

- **Element selectors** – `div`, wildcard `*`, id `#main`, classes `.box`, and arbitrary combinations like `div#main.foo.bar`.
- **Text node selection** – `text()` selects the direct text children of an element, e.g. `//p/text()` returns the text nodes inside every `<p>`; read their content with `TextContent()`.
- **Child axis** `/` – selects **direct** child elements.
- **Descendant axis** `//` – selects descendants at **any** depth.
- **Attribute predicates** – presence `[@attr]` and value `[@attr='value']` (single or double quotes).
- **Positional predicates** – 1-based `[n]` or `[last()]` among the siblings/descendants matching the rest of the step.
- **Both** a "return all matches" and a "return first match" API.
- **`Node` interface + generics** – `FindNodes`/`FindFirstNode` are generic over `Node` (see `node.go`), independent of any concrete DOM type. Calling with an `HTMLNode` – wrap your `*html.Node` in `xpath.HTMLNode{N: doc}` – yields `[]HTMLNode` / `HTMLNode` back; passing a plain `Node` yields `[]Node`. `HTMLNode` adapts `*html.Node` via its exported `N` field and, being a value type holding a single pointer, is boxed in place – the traversal adds no per-node allocation.

## Installation

```bash
go get github.com/fi3te/go-xpath
```

Requires Go 1.27+.

## Quick Start

A complete, runnable example lives in [`examples`](examples/main.go).
It parses a small HTML document, runs a few queries, and prints their results.
Run it with:

```bash
go run ./examples
```

In a nutshell: wrap the parsed `*html.Node` once in an `HTMLNode`, then query. Because `HTMLNode` is the concrete type, the type parameter `T` is inferred as `HTMLNode` and the results are typed `[]HTMLNode` / `HTMLNode`:

```go
doc, _ := html.Parse(strings.NewReader(htmlSrc))

root := xpath.HTMLNode{N: doc}
paras, _ := xpath.FindNodes(root, "//p")           // []HTMLNode
main, _ := xpath.FindFirstNode(root, "//div#main") // HTMLNode
```

## Supported subset

go-xpath is a *subset* of XPath 1.0. This section documents exactly which parts of the language are implemented and which are deliberately missing.

### Supported

**Location steps**

| Syntax | Meaning |
| ------ | ------- |
| `/`    | Separates steps; selects **direct children**. |
| `//`   | Separates steps; selects **descendants at any depth**. |
| (no leading slash) | A relative path matches against the direct children of the starting node. |
| trailing `/` | Allowed and ignored. |

**Element tests**

| Pattern | Meaning |
| ------- | ------- |
| `div`   | Any element named `div`. |
| `*`     | Any element. |
| `#main` | Any element with `id="main"`. |
| `.box`  | Any element with `box` among its `class` values. |
| `div#main.foo.bar` | Element with the given name, id and all listed classes. |
| `text()` | Any **text node** (e.g. the direct text children of an element). |

**Predicates**

| Pattern | Meaning |
| ------- | ------- |
| `[@attr]` | Element carries the attribute (presence check). |
| `[@attr='value']` / `[@attr="value"]` | Attribute equals the value. |
| `[@attr!='value']` / `[@attr!="value"]` | Attribute does **not** equal the value. |
| `[contains(@attr,'value')]` | Attribute value contains the given substring. |
| `[starts-with(@attr,'value')]` | Attribute value starts with the given substring. |
| `[ends-with(@attr,'value')]` | Attribute value ends with the given substring. |
| `[not(...)]` | Negates the whole predicate, e.g. `[not(@attr)]` (attribute absent) or `[not(contains(@attr,'v'))]`. |
| `[n]` | 1-based positional predicate among the matches of that step. |
| `[last()]` | Selects the last match of that step. |

The function predicates `contains`, `starts-with`, `ends-with` and the boolean
`not()` are only supported in this specific attribute-predicate form; they are
**not** general expression functions.

### Not supported (XPath 1.0 features outside the subset)

- **Axes** other than child and descendant: `parent`, `ancestor`, `following-sibling`, `preceding-sibling`, `following`, `preceding`, `self`, `attribute`, `namespace`, as well as the full forms like `child::div` and abbreviated `..` / `.` / `@`.
- **Non-element node types**: `comment()`, `processing-instruction()`, the root node, and attributes as a selectable axis.
- **Functions**: `position()`, `count()`, `name()`, and the rest of the XPath function library, and `contains` / `starts-with` / `ends-with` outside the attribute-predicate form above.
- **Operators**: comparison (`<`, `>`, `<=`, `>=`, `!=` outside the attribute form above), boolean (`and`, `or`, and `not()` outside the attribute form above), arithmetic (`+`, `-`, `div`, `mod`), and arbitrary expressions inside predicates.
- **Union** `|` and variable references `$name`.
- **Namespaces** on element/attribute tests.

A query that uses an unsupported construct returns an error rather than silently producing a wrong result.

## API

The whole library works on a `Node` interface, so it is independent of any
concrete DOM type.

```go
type Node interface {
	ChildNodes() iter.Seq[Node]
	Descendants() iter.Seq[Node]
	NodeKind() NodeKind
	ElementName() string
	Attribute(name string) (string, bool)
	TextContent() string
	IsNil() bool
}
```

`NodeKind` enumerates the node kinds, mirroring the XPath 1.0 node types:
`element`, `text`, `attribute`, `namespace`, `comment`,
`processing-instruction`, and the document `root`. `ElementName()` returns the
node's name (a tag name for elements) and is empty for text/comment/root nodes;
`TextContent()` returns a text node's literal text or, for an element, the
concatenation of all descendant text.

`HTMLNode` implements `Node` for `*html.Node`. It is a value type whose single
exported field `N *html.Node` holds the wrapped node, so `xpath.HTMLNode{N: doc}`
produces an `HTMLNode` (the concrete type, not a `Node` interface) – which is
what lets the `T` type parameter below be inferred as `HTMLNode`. Its `IsNil()`
method reports whether the wrapped pointer is nil; `FindNodes`/`FindFirstNode`
use it to reject a node that wraps nothing, so the library does not need to know
the concrete type. Because `HTMLNode` is a value type holding a single pointer
it is boxed into `Node` in place, so traversing a document does not allocate a
wrapper per node.

Both query functions are **generic over `Node`**, preserving the concrete node type:

```go
func FindNodes[T Node](n T, path string) ([]T, error)
func FindFirstNode[T Node](n T, path string) (T, error)
```

- With `root = xpath.HTMLNode{N: doc}` (type `HTMLNode`), `T = HTMLNode` and the result is `[]HTMLNode` / `HTMLNode`.
- Passing a `Node` interface value instead makes `T = Node`, yielding `[]Node` / `Node`.

### `FindNodes[T Node](n T, path string) ([]T, error)`

Returns **all** nodes matching `path`, searching from `n`.

- A leading `/` or `//` searches the whole subtree below `n`.
- A relative path matches against `n`'s direct children.
- Returns an empty slice (not `nil`) when nothing matches but the query is valid.

### `FindFirstNode[T Node](n T, path string) (T, error)`

Returns the **first** matching node in document order, or the zero value of `T`
(`nil` for a `Node`, `HTMLNode{}` for an `HTMLNode`) if none matches.

## Errors

An error is returned when:

- the starting node `n` is `nil`,
- the path is empty or contains no location step,
- a predicate is malformed, unsupported, or unclosed,
- multiple positional predicates appear in a single step.

Valid queries that match nothing return an empty result instead of an error.

## Acknowledgements

This project was developed with the support of artificial intelligence (AI).
The large language model **DeepSeek V4-Flash** was used to assist with writing
and reviewing parts of the codebase.
