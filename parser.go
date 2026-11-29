package xpath

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// parsePath splits a whole XPath expression into its individual location steps
// (the parts between two "/" or "//" separators), recording for each whether it
// is reached via the child axis ("/") or the descendant axis ("//"). The actual
// step parsing is delegated to parseStep. Trailing slashes are tolerated, and
// an error is returned if the path contains no step at all.
//
// Example: "//div/p[2]" -> two steps, a descendant div and a child p with
// position 2.
func parsePath(path string) ([]step, error) {
	var steps []step
	i := 0
	for i < len(path) {
		descendant := false
		if path[i] == '/' {
			if i+1 < len(path) && path[i+1] == '/' {
				descendant = true
			}
			for i < len(path) && path[i] == '/' {
				i++
			}
			if i >= len(path) {
				break // trailing slash
			}
		}
		start := i
		for i < len(path) && path[i] != '/' {
			i++
		}
		st, err := parseStep(path[start:i])
		if err != nil {
			return nil, err
		}
		st.descendant = descendant
		steps = append(steps, st)
	}
	if len(steps) == 0 {
		return nil, errors.New("no path specified")
	}
	return steps, nil
}

// parseStep parses a single location step token (the text between two "/"
// separators) into a step value. It is a thin wrapper around parseStepToken
// that assembles the selector and the positional predicate into a step.
//
// Example: parseStep("p[2]") -> step{selector{p}, positional: {n: 2}}.
func parseStep(token string) (step, error) {
	var st step
	sel, positional, err := parseStepToken(token)
	if err != nil {
		return st, err
	}
	st.sel = sel
	st.positional = positional
	return st, nil
}

// parseStepToken splits a single location step token at the first "[" into an
// element-test part (parsed by parseSelectorElement) and a predicate part
// (parsed by parseSelectorPredicates), combining the results into the returned
// selector and positional predicate (zero value if none is present).
//
// Example: parseStepToken("div.nav[@id='top'][2]") -> selector{div, classes=[nav],
// attributes=[@id='top']}, positional: {n: 2}.
func parseStepToken(token string) (selector, positional, error) {
	var sel selector
	if token == "" {
		return sel, positional{}, errors.New("empty location step")
	}
	elemPart := token
	predPart := ""
	if idx := strings.Index(token, "["); idx != -1 {
		elemPart = token[:idx]
		predPart = token[idx:]
	}
	if elemPart != "" {
		parsed, err := parseSelectorElement(elemPart)
		if err != nil {
			return sel, positional{}, err
		}
		sel = parsed
	}
	attrs, pos, err := parseSelectorPredicates(predPart)
	if err != nil {
		return sel, positional{}, err
	}
	sel.attributes = attrs
	return sel, pos, nil
}

// parseSelectorElement parses the element-test part of a step (everything before
// the first "[") into a selector and returns it. It accepts the text-node test
// "text()", an element name, "*" (any element), "#id", ".class" and arbitrary
// combinations thereof, e.g. "div#main.foo". Any other character causes an error.
func parseSelectorElement(part string) (selector, error) {
	var sel selector
	if part == "text()" {
		sel.text = true
		return sel, nil
	}
	i := 0
	if i < len(part) && part[i] == '*' {
		sel.element = "" // wildcard means any element
		i++
	} else if i < len(part) && isNameStart(part[i]) {
		start := i
		for i < len(part) && isNameChar(part[i]) {
			i++
		}
		sel.element = part[start:i]
	}
	for i < len(part) {
		switch part[i] {
		case '#':
			i++
			start := i
			for i < len(part) && isNameChar(part[i]) {
				i++
			}
			sel.id = part[start:i]
		case '.':
			i++
			start := i
			for i < len(part) && isNameChar(part[i]) {
				i++
			}
			sel.classes = append(sel.classes, part[start:i])
		default:
			return sel, fmt.Errorf("unexpected character %q in element selector %q", part[i], part)
		}
	}
	return sel, nil
}

// parseSelectorPredicates parses the "[...]" part of a step (everything from the
// first "["), returning the collected attribute constraints and the positional
// predicate, if any. Each bracket group is either a positional predicate "[n]" or
// "[last()]" (at most one per step) or an attribute predicate starting with "@"
// (delegated to parseAttributePredicate). Empty brackets are ignored; nested
// brackets inside quotes are handled by indexOfCloseBracket.
func parseSelectorPredicates(str string) ([]attrSelector, positional, error) {
	var attrs []attrSelector
	var pos positional
	i := 0
	for i < len(str) {
		if str[i] != '[' {
			return nil, pos, fmt.Errorf("unexpected character %q in predicates %q", str[i], str)
		}
		end := indexOfCloseBracket(str, i+1)
		if end == -1 {
			return nil, pos, errors.New("unclosed predicate bracket")
		}
		content := strings.TrimSpace(str[i+1 : end])
		i = end + 1

		if content == "" {
			continue
		}
		if num, ok := parsePosition(content); ok {
			if pos.isSet() {
				return nil, pos, errors.New("multiple positional predicates in one step")
			}
			pos = positional{n: num}
			continue
		}
		if content == "last()" {
			if pos.isSet() {
				return nil, pos, errors.New("multiple positional predicates in one step")
			}
			pos = positional{last: true}
			continue
		}
		attr, err := parseAttributePredicate(content)
		if err != nil {
			return nil, pos, err
		}
		attrs = append(attrs, attr)
	}
	return attrs, pos, nil
}

// parseAttributePredicate parses a single attribute predicate from a step, i.e.
// the trimmed content of one "[...]" group. It supports:
//
//   - presence:                 @attr
//   - equality:                 @attr='value' / @attr="value"
//   - inequality:               @attr!='value' / @attr!="value"
//   - string functions:         contains(@attr,'v'), starts-with(@attr,'v'),
//     ends-with(@attr,'v')
//   - whole-predicate negation: not(@attr), not(@attr='v'), not(contains(...))
//
// Anything else is rejected.
func parseAttributePredicate(content string) (attrSelector, error) {
	s := strings.TrimSpace(content)

	// not(...): a whole-predicate negation, applied recursively.
	if strings.HasPrefix(s, "not(") {
		name, args, rest, ok := splitFunctionCall(s)
		if ok && name == "not" && rest == "" {
			sel, err := parseAttributePredicate(args)
			if err != nil {
				return attrSelector{}, err
			}
			sel.negate = !sel.negate
			return sel, nil
		}
		return attrSelector{}, fmt.Errorf("unsupported predicate %q", content)
	}

	// String-function form: contains/starts-with/ends-with(@attr, 'value').
	if name, args, rest, ok := splitFunctionCall(s); ok {
		if rest != "" {
			return attrSelector{}, fmt.Errorf("unsupported predicate %q", content)
		}
		sel, err := parseStringFuncPredicate(name, args, content)
		if err != nil {
			return attrSelector{}, err
		}
		return sel, nil
	}

	// Plain attribute comparison: @attr, @attr='v' or @attr!='v'.
	if !strings.HasPrefix(s, "@") {
		return attrSelector{}, fmt.Errorf("unsupported predicate %q", content)
	}
	return parseAttrComparison(s)
}

// parseStringFuncPredicate parses the argument list of a string-function
// predicate such as contains(@attr,'value') into an attrSelector. fn is the
// function name (contains/starts-with/ends-with) parsed by the caller and is
// mapped onto the matching attrOp.
func parseStringFuncPredicate(name, args, content string) (attrSelector, error) {
	var op attrOp
	switch name {
	case "contains":
		op = attrOpContains
	case "starts-with":
		op = attrOpStartsWith
	case "ends-with":
		op = attrOpEndsWith
	default:
		return attrSelector{}, fmt.Errorf("unsupported string function %q in predicate %q", name, content)
	}

	parts := splitArgs(args)
	if len(parts) != 2 {
		return attrSelector{}, fmt.Errorf("unsupported predicate %q: expected two arguments", content)
	}
	if !strings.HasPrefix(parts[0], "@") {
		return attrSelector{}, fmt.Errorf("unsupported predicate %q: first argument must be an attribute", content)
	}
	attrName := strings.TrimSpace(parts[0][1:])
	value := trimQuotes(strings.TrimSpace(parts[1]))

	return attrSelector{name: attrName, value: value, op: op}, nil
}

// parseAttrComparison parses a plain attribute comparison: "@attr" (presence),
// "@attr='value'" (equality) or "@attr!='value'" (inequality). The '!=' form is
// checked before '=' so the '=' inside '!=' is not picked up by accident.
func parseAttrComparison(content string) (attrSelector, error) {
	inner := content[1:]
	if i := indexOfUnquotedSubstr(inner, "!="); i != -1 {
		name := strings.TrimSpace(inner[:i])
		value := trimQuotes(strings.TrimSpace(inner[i+2:]))
		return attrSelector{name: name, value: value, op: attrOpNotEquals}, nil
	}
	if eq := indexOfUnquotedEqual(inner); eq != -1 {
		name := strings.TrimSpace(inner[:eq])
		value := trimQuotes(strings.TrimSpace(inner[eq+1:]))
		return attrSelector{name: name, value: value, op: attrOpEquals}, nil
	}
	name := strings.TrimSpace(inner)
	return attrSelector{name: name, op: attrOpExists}, nil
}

// parsePosition reports whether s is a non-empty sequence of digits forming a
// positive integer and returns it. It is used to decide whether a bracket group
// is a positional predicate ("[n]") rather than an attribute predicate. Returns
// 0, false for 0 (predicates are 1-based) or any non-numeric input.
func parsePosition(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	num, err := strconv.Atoi(s)
	if err != nil || num < 1 {
		return 0, false
	}
	return num, true
}

// indexOfCloseBracket returns the index of the "]" matching the "[" that starts
// at start (the position right after the opening "["), ignoring brackets inside
// single/double quotes, or -1 if none is found.
func indexOfCloseBracket(s string, start int) int {
	inSingle, inDouble := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		if !inSingle && c == '"' {
			inDouble = !inDouble
			continue
		}
		if !inDouble && c == '\'' {
			inSingle = !inSingle
			continue
		}
		if c == ']' && !inSingle && !inDouble {
			return i
		}
	}
	return -1
}

// splitFunctionCall extracts a function call of the form "name(arguments)" from
// the start of s, honoring quotes inside the arguments. It returns the function
// name, the trimmed argument list, the remainder of s after the closing
// parenthesis, and whether a call was found.
func splitFunctionCall(s string) (name, args, rest string, ok bool) {
	i := 0
	for i < len(s) && isNameChar(s[i]) {
		i++
	}
	if i == 0 || i >= len(s) || s[i] != '(' {
		return "", "", "", false
	}
	end := indexOfClosingParen(s, i+1)
	if end == -1 {
		return "", "", "", false
	}
	return s[:i], s[i+1 : end], s[end+1:], true
}

// splitArgs splits a comma-separated argument list, honoring single/double
// quotes so a quoted value containing a comma stays a single argument.
func splitArgs(s string) []string {
	var args []string
	inSingle, inDouble := false, false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == ',' && !inSingle && !inDouble {
			args = append(args, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	args = append(args, strings.TrimSpace(s[start:]))
	return args
}

// indexOfClosingParen returns the index of the ")" matching the "(" that starts
// at start (the position right after the opening "("), honoring nested
// parentheses and ignoring everything inside single/double quotes, or -1 if none
// is found.
func indexOfClosingParen(s string, start int) int {
	inSingle, inDouble := false, false
	depth := 0
	for i := start; i < len(s); i++ {
		c := s[i]
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == '(' && !inSingle && !inDouble {
			depth++
			continue
		}
		if c == ')' && !inSingle && !inDouble {
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// indexOfUnquotedEqual returns the index of the first "=" outside single/double
// quotes, or -1 if there is none. It is used to separate an attribute name from
// its value inside a predicate such as "[@data-x='1']".
func indexOfUnquotedEqual(s string) int {
	return indexOfUnquotedSubstr(s, "=")
}

// indexOfUnquotedSubstr returns the index of the first occurrence of substr
// outside single/double quotes, or -1 if there is none. It is used to locate
// comparison operators such as "=" and "!=" inside attribute predicates while
// ignoring operators that appear inside quoted values.
func indexOfUnquotedSubstr(s, substr string) int {
	inSingle, inDouble := false, false
	for i := 0; i+len(substr) <= len(s); i++ {
		c := s[i]
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if !inSingle && !inDouble && strings.HasPrefix(s[i:], substr) {
			return i
		}
	}
	return -1
}

// trimQuotes strips a matching pair of surrounding single or double quotes from
// s, if present, leaving the input unchanged otherwise. It is applied to
// attribute values so that the quotes in "[@data-x='1']" do not become part of
// the stored value.
func trimQuotes(s string) string {
	if len(s) >= 2 {
		first, last := s[0], s[len(s)-1]
		if (first == '\'' && last == '\'') || (first == '"' && last == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// isNameStart reports whether c is a valid first character of an XML/HTML
// element or attribute name, i.e. a Latin letter or the underscore.
func isNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isNameChar reports whether c is a valid character inside an XML/HTML name,
// i.e. everything allowed by isNameStart plus digits, "-" and "_".
func isNameChar(c byte) bool {
	return isNameStart(c) || (c >= '0' && c <= '9') || c == '-' || c == '_'
}
