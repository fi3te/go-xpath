package xpath

import (
	"reflect"
	"testing"
)

func TestParsePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    []step
		wantErr bool
	}{
		{
			name: "single child step",
			path: "div",
			want: []step{{sel: selector{element: "div"}}},
		},
		{
			name: "single descendant step",
			path: "//div",
			want: []step{{sel: selector{element: "div"}, descendant: true}},
		},
		{
			name: "child then child",
			path: "div/p",
			want: []step{
				{sel: selector{element: "div"}},
				{sel: selector{element: "p"}},
			},
		},
		{
			name: "descendant then child",
			path: "//div/p",
			want: []step{
				{sel: selector{element: "div"}, descendant: true},
				{sel: selector{element: "p"}},
			},
		},
		{
			name: "three steps with position and class",
			path: "//div/p[2]/span.text",
			want: []step{
				{sel: selector{element: "div"}, descendant: true},
				{sel: selector{element: "p"}, positional: positional{n: 2}},
				{sel: selector{element: "span", classes: []string{"text"}}},
			},
		},
		{
			name:    "leading descendant slash",
			path:    "//",
			want:    nil,
			wantErr: true,
		},
		{
			name: "trailing slash tolerated",
			path: "div/p/",
			want: []step{
				{sel: selector{element: "div"}},
				{sel: selector{element: "p"}},
			},
		},
		{
			name:    "empty path",
			path:    "",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "only slashes",
			path:    "///",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "parse error propagates",
			path:    "div[foo]",
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePath(tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parsePath(%q) error = %v, wantErr %v", tt.path, err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parsePath(%q) = %+v, want %+v", tt.path, got, tt.want)
			}
		})
	}
}

func TestParseStep(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		want    step
		wantErr bool
	}{
		{
			name:  "plain element",
			token: "div",
			want:  step{sel: selector{element: "div"}},
		},
		{
			name:  "element with positional predicate",
			token: "p[2]",
			want:  step{sel: selector{element: "p"}, positional: positional{n: 2}},
		},
		{
			name:  "element with last() positional predicate",
			token: "p[last()]",
			want:  step{sel: selector{element: "p"}, positional: positional{last: true}},
		},
		{
			name:  "combined selector",
			token: "div#main.box",
			want:  step{sel: selector{element: "div", id: "main", classes: []string{"box"}}},
		},
		{
			name:    "empty token",
			token:   "",
			want:    step{},
			wantErr: true,
		},
		{
			name:    "unsupported predicate",
			token:   "div[foo]",
			want:    step{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseStep(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseStep(%q) error = %v, wantErr %v", tt.token, err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseStep(%q) = %+v, want %+v", tt.token, got, tt.want)
			}
		})
	}
}

func TestParseSelectorElement(t *testing.T) {
	tests := []struct {
		name    string
		part    string
		want    selector
		wantErr bool
	}{
		{
			name: "element name",
			part: "div",
			want: selector{element: "div"},
		},
		{
			name: "wildcard",
			part: "*",
			want: selector{element: ""},
		},
		{
			name: "text node test",
			part: "text()",
			want: selector{text: true},
		},
		{
			name: "id",
			part: "#main",
			want: selector{id: "main"},
		},
		{
			name: "single class",
			part: ".box",
			want: selector{classes: []string{"box"}},
		},
		{
			name: "multiple classes",
			part: ".container.box",
			want: selector{classes: []string{"container", "box"}},
		},
		{
			name: "element id and classes",
			part: "div#main.foo.bar",
			want: selector{element: "div", id: "main", classes: []string{"foo", "bar"}},
		},
		{
			name: "empty part",
			part: "",
			want: selector{},
		},
		{
			name:    "unexpected character",
			part:    "div$foo",
			want:    selector{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSelectorElement(tt.part)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSelectorElement(%q) error = %v, wantErr %v", tt.part, err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseSelectorElement(%q) = %+v, want %+v", tt.part, got, tt.want)
			}
		})
	}
}

func TestParseSelectorPredicates(t *testing.T) {
	tests := []struct {
		name    string
		str     string
		wantAtt []attrSelector
		wantPos positional
		wantErr bool
	}{
		{
			name: "empty string",
			str:  "",
		},
		{
			name: "empty brackets ignored",
			str:  "[]",
		},
		{
			name:    "attribute value",
			str:     "[@data-x='1']",
			wantAtt: []attrSelector{{name: "data-x", value: "1", op: attrOpEquals}},
		},
		{
			name:    "positional",
			str:     "[2]",
			wantPos: positional{n: 2},
		},
		{
			name:    "last() positional",
			str:     "[last()]",
			wantPos: positional{last: true},
		},
		{
			name:    "attribute then position",
			str:     "[@id][3]",
			wantAtt: []attrSelector{{name: "id", op: attrOpExists}},
			wantPos: positional{n: 3},
		},
		{
			name:    "attribute then last()",
			str:     "[@id][last()]",
			wantAtt: []attrSelector{{name: "id", op: attrOpExists}},
			wantPos: positional{last: true},
		},
		{
			name:    "multiple attributes",
			str:     "[@a='1'][@b]",
			wantAtt: []attrSelector{{name: "a", value: "1", op: attrOpEquals}, {name: "b", op: attrOpExists}},
		},
		{
			name:    "unclosed bracket",
			str:     "[@id",
			wantErr: true,
		},
		{
			name:    "multiple positional",
			str:     "[2][3]",
			wantErr: true,
		},
		{
			name:    "last() combined with position",
			str:     "[2][last()]",
			wantErr: true,
		},
		{
			name:    "unsupported predicate",
			str:     "[foo]",
			wantErr: true,
		},
		{
			name:    "unexpected character",
			str:     "x",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotAtt, gotPos, err := parseSelectorPredicates(tt.str)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSelectorPredicates(%q) error = %v, wantErr %v", tt.str, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if !reflect.DeepEqual(gotAtt, tt.wantAtt) {
				t.Errorf("parseSelectorPredicates(%q) attributes = %+v, want %+v", tt.str, gotAtt, tt.wantAtt)
			}
			if gotPos != tt.wantPos {
				t.Errorf("parseSelectorPredicates(%q) position = %+v, want %+v", tt.str, gotPos, tt.wantPos)
			}
		})
	}
}

func TestParseAttributePredicate(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    attrSelector
		wantErr bool
	}{
		{
			name:    "presence check",
			content: "@class",
			want:    attrSelector{name: "class", op: attrOpExists},
		},
		{
			name:    "single quoted value",
			content: "@data-x='1'",
			want:    attrSelector{name: "data-x", value: "1", op: attrOpEquals},
		},
		{
			name:    "double quoted value",
			content: `@title="hi there"`,
			want:    attrSelector{name: "title", value: "hi there", op: attrOpEquals},
		},
		{
			name:    "value with surrounding spaces",
			content: "@data-x = ' 1 '",
			want:    attrSelector{name: "data-x", value: " 1 ", op: attrOpEquals},
		},
		{
			name:    "not equals single quoted",
			content: "@data-x!='1'",
			want:    attrSelector{name: "data-x", value: "1", op: attrOpNotEquals},
		},
		{
			name:    "not equals with spaces",
			content: "@data-x != '1'",
			want:    attrSelector{name: "data-x", value: "1", op: attrOpNotEquals},
		},
		{
			name:    "not equals double quoted",
			content: `@title!="hi"`,
			want:    attrSelector{name: "title", value: "hi", op: attrOpNotEquals},
		},
		{
			name:    "contains",
			content: "contains(@class,'box')",
			want:    attrSelector{name: "class", value: "box", op: attrOpContains},
		},
		{
			name:    "contains with spaces",
			content: "contains( @class , 'box' )",
			want:    attrSelector{name: "class", value: "box", op: attrOpContains},
		},
		{
			name:    "contains value with comma",
			content: "contains(@class,'a,b')",
			want:    attrSelector{name: "class", value: "a,b", op: attrOpContains},
		},
		{
			name:    "starts-with",
			content: "starts-with(@id,'pre')",
			want:    attrSelector{name: "id", value: "pre", op: attrOpStartsWith},
		},
		{
			name:    "ends-with",
			content: "ends-with(@href,'.pdf')",
			want:    attrSelector{name: "href", value: ".pdf", op: attrOpEndsWith},
		},
		{
			name:    "not presence",
			content: "not(@disabled)",
			want:    attrSelector{name: "disabled", op: attrOpExists, negate: true},
		},
		{
			name:    "not equals wrapped",
			content: "not(@data-x='1')",
			want:    attrSelector{name: "data-x", value: "1", op: attrOpEquals, negate: true},
		},
		{
			name:    "not contains",
			content: "not(contains(@class,'box'))",
			want:    attrSelector{name: "class", value: "box", op: attrOpContains, negate: true},
		},
		{
			name:    "missing @",
			content: "class",
			wantErr: true,
		},
		{
			name:    "empty content",
			content: "",
			wantErr: true,
		},
		{
			name:    "unsupported function",
			content: "substring(@class,'x')",
			wantErr: true,
		},
		{
			name:    "not with empty inner",
			content: "not()",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAttributePredicate(tt.content)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseAttributePredicate(%q) error = %v, wantErr %v", tt.content, err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseAttributePredicate(%q) = %+v, want %+v", tt.content, got, tt.want)
			}
		})
	}
}

func TestParsePosition(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
		ok   bool
	}{
		{"plain", "2", 2, true},
		{"multidigit", "12", 12, true},
		{"zero", "0", 0, false},
		{"empty", "", 0, false},
		{"non numeric", "3x", 0, false},
		{"spaces", " 2", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parsePosition(tt.s)
			if ok != tt.ok {
				t.Errorf("parsePosition(%q) ok = %v, want %v", tt.s, ok, tt.ok)
			}
			if got != tt.want {
				t.Errorf("parsePosition(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}

func TestIndexOfCloseBracket(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		start int
		want  int
	}{
		{"simple", "abc]", 0, 3},
		{"nested quotes skip bracket", "['a]b'][2]", 0, 6},
		{"double quotes skip bracket", `["a]b"][2]`, 0, 6},
		{"no closing bracket", "abc", 0, -1},
		{"empty string", "", 0, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := indexOfCloseBracket(tt.s, tt.start)
			if got != tt.want {
				t.Errorf("indexOfCloseBracket(%q, %d) = %d, want %d", tt.s, tt.start, got, tt.want)
			}
		})
	}
}

func TestIndexOfUnquotedEqual(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"simple", "a=b", 1},
		{"equals inside quotes skipped", "data-x='a=b'", 6},
		{"no equals", "abc", -1},
		{"empty string", "", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := indexOfUnquotedEqual(tt.s)
			if got != tt.want {
				t.Errorf("indexOfUnquotedEqual(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}

func TestTrimQuotes(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"single quotes", "'1'", "1"},
		{"double quotes", `"ab"`, "ab"},
		{"no quotes", "plain", "plain"},
		{"unmatched single", "'a", "'a"},
		{"unmatched double", `a"`, `a"`},
		{"empty", "", ""},
		{"lone quote", "'", "'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := trimQuotes(tt.s)
			if got != tt.want {
				t.Errorf("trimQuotes(%q) = %q, want %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestIsNameStart(t *testing.T) {
	tests := []struct {
		c    byte
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'_', true},
		{'0', false},
		{'-', false},
		{'.', false},
		{'/', false},
	}
	for _, tt := range tests {
		if got := isNameStart(tt.c); got != tt.want {
			t.Errorf("isNameStart(%q) = %v, want %v", tt.c, got, tt.want)
		}
	}
}

func TestIsNameChar(t *testing.T) {
	tests := []struct {
		c    byte
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'_', true},
		{'0', true},
		{'9', true},
		{'-', true},
		{'.', false},
		{'#', false},
		{' ', false},
	}
	for _, tt := range tests {
		if got := isNameChar(tt.c); got != tt.want {
			t.Errorf("isNameChar(%q) = %v, want %v", tt.c, got, tt.want)
		}
	}
}
