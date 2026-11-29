package xpath

import "errors"

// FindNodes returns all nodes matching the given XPath expression, searching
// from the starting node n. n may be any Node implementation.
//
// Supported syntax:
//   - "/" separates location steps and selects direct children.
//   - "//" selects descendants at any depth (all levels).
//   - "div", "*" (any element), "#id", ".class" and combinations of them.
//   - Attribute predicates "[@attr]" and "[@attr='value']".
//   - Positional predicate "[n]" (1-based) or "[last()]" among the direct
//     siblings (or descendants) matching the rest of the step.
//
// A leading "/" or "//" searches from n (the whole subtree below it); a
// relative path (no leading slash) matches against n's direct children.
func FindNodes[T Node](n T, path string) ([]T, error) {
	if isNilNode(n) {
		return nil, errors.New("no node as starting point given")
	}
	if path == "" {
		return nil, errors.New("no path specified")
	}
	steps, err := parsePath(path)
	if err != nil {
		return nil, err
	}
	return convert[T](walkSteps(n, steps)), nil
}

// FindFirstNode returns the first node matching the given XPath in document
// order, or the zero value of T if no node matches. Like FindNodes it is
// generic over Node, preserving the concrete node type.
func FindFirstNode[T Node](n T, path string) (T, error) {
	nodes, err := FindNodes(n, path)
	if err != nil {
		var zero T
		return zero, err
	}
	if len(nodes) == 0 {
		var zero T
		return zero, nil
	}
	return nodes[0], nil
}

// isNilNode reports whether n is nil. It covers both a nil Node interface
// value (nothing is stored in it) and a Node implementation whose underlying
// document node is nil, which the implementation itself reports through its
// IsNil method.
func isNilNode(n Node) bool {
	return n == nil || n.IsNil()
}

// convert re-asserts a slice of Node interface values to the concrete type T.
// It runs exactly once at the end of a query, not per location step, and is
// safe as long as T matches the node type produced by the traversal (see
// FindNodes).
func convert[T Node](nodes []Node) []T {
	out := make([]T, len(nodes))
	for i, c := range nodes {
		out[i] = c.(T)
	}
	return out
}

// walkSteps walks the parsed location steps over the document model starting
// at start and returns the matching nodes in document order. It operates on
// the Node interface and is shared by every concrete instantiation of
// FindNodes.
func walkSteps(start Node, steps []step) []Node {
	contexts := []Node{start}
	for _, st := range steps {
		var next []Node
		for _, ctx := range contexts {
			next = append(next, applyStep(ctx, st)...)
		}
		if len(next) == 0 {
			return []Node{}
		}
		contexts = next
	}
	return contexts
}

// applyStep collects all nodes reachable from ctx that match st, iterating the
// Node interface's child/descendant iterators.
func applyStep(ctx Node, st step) []Node {
	var candidates []Node
	if st.descendant {
		for c := range ctx.Descendants() {
			if st.sel.matches(c) {
				candidates = append(candidates, c)
			}
		}
	} else {
		for c := range ctx.ChildNodes() {
			if st.sel.matches(c) {
				candidates = append(candidates, c)
			}
		}
	}
	if st.positional.last {
		if len(candidates) == 0 {
			return nil
		}
		return []Node{candidates[len(candidates)-1]}
	}
	if st.positional.n > 0 {
		if st.positional.n <= len(candidates) {
			return []Node{candidates[st.positional.n-1]}
		}
		return nil
	}
	return candidates
}
