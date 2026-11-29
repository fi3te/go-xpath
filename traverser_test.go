package xpath

import (
	"iter"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func parseDoc(t *testing.T, markup string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		t.Fatalf("html.Parse: %v", err)
	}
	return doc
}

func findNodes(t *testing.T, n Node, path string) []Node {
	t.Helper()
	nodes, err := FindNodes(n, path)
	if err != nil {
		t.Fatalf("FindNodes(%q): %v", path, err)
	}
	return nodes
}

func nodeText(n Node) string {
	if hn, ok := n.(HTMLNode); ok && hn.N != nil && hn.N.FirstChild != nil {
		return hn.N.FirstChild.Data
	}
	return ""
}

func TestFindNodes(t *testing.T) {
	doc := parseDoc(t, `
<html><body>
	<div id="main" class="container box">
		<p class="text first">A</p>
		<p class="text">B</p>
		<span data-x="1" class="text">C</span>
	</div>
	<div>
		<p class="text other">D</p>
	</div>
</body></html>`)

	tests := []struct {
		name string
		path string
		want int
	}{
		{"descendant div", "//div", 2},
		{"descendant p", "//p", 3},
		{"descendant span", "//span", 1},
		{"all elements (incl. implicit head)", "//*", 9},
		{"child axis div/p", "//div/p", 3},
		{"id selector", "//div#main", 1},
		{"class selector", "//p.text", 3},
		{"exact class attribute match", "//p[@class='text']", 1},
		{"has class attribute", "//p[@class]", 3},
		{"attribute value", "//span[@data-x='1']", 1},
		{"attribute mismatch", "//span[@data-x='2']", 0},
		{"position child in each div", "//div/p[2]", 1},
		{"position descendant", "//p[2]", 1},
		{"position out of range", "//div[9]", 0},
		{"combined selector", "//div#main.box", 1},
		{"wildcard with class", "//.text", 4},
		{"nested descendant", "//div//p", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findNodes(t, HTMLNode{N: doc}, tt.path)
			if len(got) != tt.want {
				t.Errorf("FindNodes(%q) = %d nodes, want %d", tt.path, len(got), tt.want)
			}
		})
	}
}

func TestFindNodesPositionSelection(t *testing.T) {
	doc := parseDoc(t, `
<html><body>
	<div><p>A</p><p>B</p><p>C</p></div>
</body></html>`)

	nodes := findNodes(t, HTMLNode{N: doc}, "//p[2]")
	if len(nodes) != 1 {
		t.Fatalf("//p[2] = %d nodes, want 1", len(nodes))
	}
	if text := nodeText(nodes[0]); text != "B" {
		t.Errorf("//p[2] text = %q, want %q", text, "B")
	}

	last := findNodes(t, HTMLNode{N: doc}, "//p[last()]")
	if len(last) != 1 {
		t.Fatalf("//p[last()] = %d nodes, want 1", len(last))
	}
	if text := nodeText(last[0]); text != "C" {
		t.Errorf("//p[last()] text = %q, want %q", text, "C")
	}
}

func TestFindNodesChildAxisFromContext(t *testing.T) {
	doc := parseDoc(t, `
<html><body>
	<div id="main"><p>A</p><p>B</p></div>
	<div id="other"><p>C</p></div>
</body></html>`)

	body := findNodes(t, HTMLNode{N: doc}, "//body")[0]

	// Relative path: direct children of context matching the step.
	if got := findNodes(t, body, "div"); len(got) != 2 {
		t.Errorf(`body/div = %d nodes, want 2`, len(got))
	}
	if got := findNodes(t, body, "div#other"); len(got) != 1 {
		t.Errorf(`body/div#other = %d nodes, want 1`, len(got))
	}
	if got := findNodes(t, body, "div/p"); len(got) != 3 {
		t.Errorf(`body/div/p = %d nodes, want 3`, len(got))
	}

	// Start from a deeper context: / searches the subtree below it.
	main := findNodes(t, HTMLNode{N: doc}, "//div#main")[0]
	if got := findNodes(t, main, "/p[2]"); len(got) != 1 {
		t.Errorf(`main//p[2] = %d nodes, want 1`, len(got))
	}
}

func TestFindFirstNode(t *testing.T) {
	doc := parseDoc(t, `
<html><body>
	<div><p>A</p><p>B</p></div>
</body></html>`)

	first, err := FindFirstNode(HTMLNode{N: doc}, "//p")
	if err != nil {
		t.Fatalf("FindFirstNode: %v", err)
	}
	if text := nodeText(first); text != "A" {
		t.Errorf("FindFirstNode text = %q, want %q", text, "A")
	}

	none, err := FindFirstNode(HTMLNode{N: doc}, "//span")
	if err != nil {
		t.Fatalf("FindFirstNode(none): %v", err)
	}
	if none != (HTMLNode{}) {
		t.Errorf("FindFirstNode(none) = %v, want zero value", none)
	}
}

func TestFindNodesText(t *testing.T) {
	doc := parseDoc(t, `<html><body><div><p>A</p><p>B</p>tail</div></body></html>`)

	all := findNodes(t, HTMLNode{N: doc}, "//p/text()")
	if len(all) != 2 {
		t.Fatalf(`//p/text() = %d nodes, want 2`, len(all))
	}
	for i, n := range all {
		if n.NodeKind() != TextNode {
			t.Errorf("//p/text()[%d] NodeKind() = %q, want %q", i, n.NodeKind(), TextNode)
		}
		if n.ElementName() != "" {
			t.Errorf("//p/text()[%d] ElementName() = %q, want empty", i, n.ElementName())
		}
	}
	if got := all[0].TextContent(); got != "A" {
		t.Errorf("//p/text()[0] TextContent() = %q, want %q", got, "A")
	}
	if got := all[1].TextContent(); got != "B" {
		t.Errorf("//p/text()[1] TextContent() = %q, want %q", got, "B")
	}

	// text() selects direct child text nodes, so only "tail" (not the <p> children).
	tails := findNodes(t, HTMLNode{N: doc}, "//div/text()")
	if len(tails) != 1 {
		t.Fatalf(`//div/text() = %d nodes, want 1`, len(tails))
	}
	if got := tails[0].TextContent(); got != "tail" {
		t.Errorf(`//div/text() TextContent() = %q, want "tail"`, got)
	}

	// Relative path: direct text children of the context node.
	main := findNodes(t, HTMLNode{N: doc}, "//div")[0]
	if got := findNodes(t, main, "text()"); len(got) != 1 {
		t.Errorf(`main/text() = %d nodes, want 1`, len(got))
	}
}

func TestFindNodesTextNoMatch(t *testing.T) {
	doc := parseDoc(t, `<html><body><div id="x"><p>A</p></div></body></html>`)

	// A div with no direct text content matches nothing.
	div := findNodes(t, HTMLNode{N: doc}, "//div")[0]
	if got := findNodes(t, div, "text()"); len(got) != 0 {
		t.Errorf(`div/text() = %d nodes, want 0`, len(got))
	}
}

func TestFindNodesAttributeOperators(t *testing.T) {
	doc := parseDoc(t, `
<html><body>
	<div>
		<p class="box primary">A</p>
		<p class="box">B</p>
		<p class="other">C</p>
		<span data-x="1" data-name="prefix-main-suffix">D</span>
		<button disabled>E</button>
		<button>F</button>
	</div>
</body></html>`)

	tests := []struct {
		name string
		path string
		want int
	}{
		{"attribute not equal", "//p[@class!='box']", 2},
		{"attribute not equal double", `//p[@class!="other"]`, 2},
		{"attribute not equal no match", "//p[@class!='x']", 3},
		{"contains", "//p[contains(@class,'box')]", 2},
		{"contains no match", "//p[contains(@class,'zzz')]", 0},
		{"starts-with", "//p[starts-with(@class,'box')]", 2},
		{"starts-with no match", "//p[starts-with(@class,'x')]", 0},
		{"ends-with", "//span[ends-with(@data-name,'suffix')]", 1},
		{"ends-with no match", "//span[ends-with(@data-name,'prefix')]", 0},
		{"not presence", "//button[not(@disabled)]", 1},
		{"not presence no match", "//button[not(@data-x)]", 2},
		{"not equals", "//span[not(@data-x='2')]", 1},
		{"not contains", "//p[not(contains(@class,'box'))]", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findNodes(t, HTMLNode{N: doc}, tt.path)
			if len(got) != tt.want {
				t.Errorf("FindNodes(%q) = %d nodes, want %d", tt.path, len(got), tt.want)
			}
		})
	}
}

// testNilNode is a Node implementation that does not wrap an HTML node and is
// always nil. It proves that nil detection goes through the interface's IsNil
// method and does not depend on the concrete HTMLNode type.
type testNilNode struct{}

func (testNilNode) ChildNodes() iter.Seq[Node]           { return nil }
func (testNilNode) Descendants() iter.Seq[Node]          { return nil }
func (testNilNode) NodeKind() NodeKind                   { return "" }
func (testNilNode) ElementName() string                  { return "" }
func (testNilNode) Attribute(name string) (string, bool) { return "", false }
func (testNilNode) TextContent() string                  { return "" }
func (testNilNode) IsNil() bool                          { return true }

func TestFindNodesErrors(t *testing.T) {
	doc := parseDoc(t, `<html><body></body></html>`)

	if _, err := FindNodes[Node](nil, "//div"); err == nil {
		t.Error("expected error for nil node")
	}
	if _, err := FindNodes(HTMLNode{N: nil}, "//div"); err == nil {
		t.Error("expected error for HTMLNode wrapping a nil node")
	}
	if _, err := FindNodes(testNilNode{}, "//div"); err == nil {
		t.Error("expected error for a nil non-HTML Node implementation")
	}
	if _, err := FindNodes(HTMLNode{N: doc}, ""); err == nil {
		t.Error("expected error for empty path")
	}
	if _, err := FindNodes(HTMLNode{N: doc}, "//div[foo]"); err == nil {
		t.Error("expected error for unsupported predicate")
	}
	if _, err := FindNodes(HTMLNode{N: doc}, "//div[2][3]"); err == nil {
		t.Error("expected error for multiple positional predicates")
	}
}
