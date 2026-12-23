package main

// The head of a story (geschichten/<schluessel>.md) is YAML between two lines
// "---". The repo has no YAML library and gets none for this: the reader below
// knows exactly the part of YAML the heads use (GESCHICHTEN-PROMPT.md) and
// refuses everything else with the line, so a head never means something
// other than it looks.
//
//	key: plain, "double" or 'single' scalar      # comment
//	key: [a, "b"]  or  {k: v, k2: "w"}           flow list and map, nestable
//	key:                                          block list of scalars or maps
//	  - a
//	  - k: v
//	    k2: w
//	key:                                          nested map
//	  k: v
//	key: >  (or |)                                folded (or literal) text
//	  lines

import (
	"fmt"
	"strings"
)

type yKind int

const (
	yScalar yKind = iota
	yList
	yMap
)

// yNode is one value of the head. Line is where it starts in the file.
type yNode struct {
	Kind yKind
	Line int
	Str  string
	List []*yNode
	Keys []string // map keys in file order
	Map  map[string]*yNode
}

type fmLine struct {
	n      int    // line number in the file
	indent int    // leading spaces
	text   string // without the indent
}

type fmParser struct {
	lines []fmLine
	i     int
}

func fmErr(line int, format string, a ...any) error {
	return fmt.Errorf("head, line %d: %s", line, fmt.Sprintf(format, a...))
}

// parseFrontmatter splits a story file into its head and its body; bodyLine is
// the file line the body starts on.
func parseFrontmatter(src string) (head *yNode, body string, bodyLine int, err error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	all := strings.Split(src, "\n")
	if len(all) == 0 || all[0] != "---" {
		return nil, "", 0, fmErr(1, "the file does not start with ---")
	}
	end := -1
	for i := 1; i < len(all); i++ {
		if all[i] == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, "", 0, fmErr(1, "the end of the head (---) is missing")
	}
	p := &fmParser{}
	for i := 1; i < end; i++ {
		raw := all[i]
		if strings.Contains(raw, "\t") {
			return nil, "", 0, fmErr(i+1, "tab; indent with spaces only")
		}
		text := strings.TrimLeft(raw, " ")
		p.lines = append(p.lines, fmLine{n: i + 1, indent: len(raw) - len(text), text: strings.TrimRight(text, " ")})
	}
	p.skipBlank()
	head = &yNode{Kind: yMap, Line: 2, Map: map[string]*yNode{}}
	if p.i < len(p.lines) {
		if head, err = p.mapAt(0); err != nil {
			return nil, "", 0, err
		}
	}
	if p.skipBlank(); p.i < len(p.lines) {
		l := p.lines[p.i]
		return nil, "", 0, fmErr(l.n, "the indentation does not fit: %q", l.text)
	}
	return head, strings.Join(all[end+1:], "\n"), end + 2, nil
}

// skipBlank steps over empty lines and comment lines.
func (p *fmParser) skipBlank() {
	for p.i < len(p.lines) && (p.lines[p.i].text == "" || strings.HasPrefix(p.lines[p.i].text, "#")) {
		p.i++
	}
}

func isListItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

// block reads the list or map that starts at the current line.
func (p *fmParser) block(indent int) (*yNode, error) {
	if isListItem(p.lines[p.i].text) {
		return p.listAt(indent)
	}
	return p.mapAt(indent)
}

func (p *fmParser) mapAt(indent int) (*yNode, error) {
	m := &yNode{Kind: yMap, Line: p.lines[p.i].n, Map: map[string]*yNode{}}
	for p.skipBlank(); p.i < len(p.lines); p.skipBlank() {
		l := p.lines[p.i]
		if l.indent < indent || (l.indent == indent && isListItem(l.text)) {
			break
		}
		if l.indent > indent {
			return nil, fmErr(l.n, "the indentation does not fit: %q", l.text)
		}
		key, rest, ok := splitKey(l.text)
		if !ok {
			return nil, fmErr(l.n, "expected \"key: value\", found %q", l.text)
		}
		if _, dup := m.Map[key]; dup {
			return nil, fmErr(l.n, "%s is there twice", key)
		}
		p.i++
		v, err := p.value(rest, l, indent)
		if err != nil {
			return nil, err
		}
		m.Keys = append(m.Keys, key)
		m.Map[key] = v
	}
	return m, nil
}

func (p *fmParser) listAt(indent int) (*yNode, error) {
	list := &yNode{Kind: yList, Line: p.lines[p.i].n}
	for p.skipBlank(); p.i < len(p.lines); p.skipBlank() {
		l := p.lines[p.i]
		if l.indent != indent || !isListItem(l.text) {
			if l.indent > indent {
				return nil, fmErr(l.n, "the indentation does not fit: %q", l.text)
			}
			break
		}
		rest := strings.TrimSpace(strings.TrimPrefix(l.text, "-"))
		if _, _, isMap := splitKey(rest); isMap && !strings.ContainsAny(rest[:1], `"'[{`) {
			// "- k: v" starts a map whose keys stand where k stands
			keyIndent := indent + len(l.text) - len(strings.TrimLeft(strings.TrimPrefix(l.text, "-"), " "))
			p.lines[p.i] = fmLine{n: l.n, indent: keyIndent, text: rest}
			item, err := p.mapAt(keyIndent)
			if err != nil {
				return nil, err
			}
			list.List = append(list.List, item)
			continue
		}
		p.i++
		v, err := p.value(rest, l, indent)
		if err != nil {
			return nil, err
		}
		list.List = append(list.List, v)
	}
	return list, nil
}

// splitKey splits "key: rest" or "key:"; a key is a plain word.
func splitKey(text string) (key, rest string, ok bool) {
	k, r, found := strings.Cut(text, ":")
	if !found || k == "" || strings.ContainsAny(k, ` "'[]{}#,`) {
		return "", "", false
	}
	if r != "" && r[0] != ' ' {
		return "", "", false
	}
	return k, strings.TrimSpace(r), true
}

// value reads what follows a key or a dash: a nested block, block text, a flow
// collection or a scalar.
func (p *fmParser) value(rest string, l fmLine, indent int) (*yNode, error) {
	rest = stripComment(rest)
	switch {
	case rest == "":
		p.skipBlank()
		if p.i < len(p.lines) {
			next := p.lines[p.i]
			if next.indent > indent || (next.indent == indent && isListItem(next.text) && !isListItem(l.text)) {
				return p.block(next.indent)
			}
		}
		return &yNode{Kind: yScalar, Line: l.n}, nil
	case rest == ">" || rest == "|" || rest == ">-" || rest == "|-":
		return p.blockText(rest[0] == '>', l, indent), nil
	case rest[0] == '[' || rest[0] == '{':
		f := &flow{s: []rune(rest), line: l.n}
		v, err := f.value()
		if err != nil {
			return nil, err
		}
		if f.skipSpace(); f.pos < len(f.s) {
			return nil, fmErr(l.n, "something follows %c…%c: %q", rest[0], f.s[f.pos-1], string(f.s[f.pos:]))
		}
		return v, nil
	case rest[0] == '"' || rest[0] == '\'':
		f := &flow{s: []rune(rest), line: l.n}
		s, err := f.quoted()
		if err != nil {
			return nil, err
		}
		if f.skipSpace(); f.pos < len(f.s) {
			return nil, fmErr(l.n, "something follows the quoted text: %q", string(f.s[f.pos:]))
		}
		return &yNode{Kind: yScalar, Line: l.n, Str: s}, nil
	}
	return &yNode{Kind: yScalar, Line: l.n, Str: rest}, nil
}

// stripComment drops " # …" outside quotes.
func stripComment(s string) string {
	var quote rune
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#' && (i == 0 || s[i-1] == ' '):
			return strings.TrimSpace(s[:i])
		}
	}
	return strings.TrimSpace(s)
}

// blockText reads the indented lines of a ">" or "|" value. Folded text joins
// lines with a space and keeps blank lines as line breaks.
func (p *fmParser) blockText(folded bool, l fmLine, indent int) *yNode {
	var parts []string
	for p.i < len(p.lines) {
		cur := p.lines[p.i]
		if cur.text != "" && cur.indent <= indent {
			break
		}
		parts = append(parts, cur.text)
		p.i++
	}
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if !folded {
		return &yNode{Kind: yScalar, Line: l.n, Str: strings.Join(parts, "\n")}
	}
	var b strings.Builder
	for i, s := range parts {
		switch {
		case s == "":
			b.WriteString("\n")
		case i > 0 && parts[i-1] != "":
			b.WriteString(" " + s)
		default:
			b.WriteString(s)
		}
	}
	return &yNode{Kind: yScalar, Line: l.n, Str: b.String()}
}

// flow reads one flow value: [..], {..}, a quoted or a plain scalar.
type flow struct {
	s    []rune
	pos  int
	line int
}

func (f *flow) skipSpace() {
	for f.pos < len(f.s) && f.s[f.pos] == ' ' {
		f.pos++
	}
}

func (f *flow) value() (*yNode, error) {
	f.skipSpace()
	if f.pos >= len(f.s) {
		return nil, fmErr(f.line, "a value is missing")
	}
	switch f.s[f.pos] {
	case '[':
		return f.collection(']')
	case '{':
		return f.collection('}')
	case '"', '\'':
		s, err := f.quoted()
		return &yNode{Kind: yScalar, Line: f.line, Str: s}, err
	}
	start := f.pos
	for f.pos < len(f.s) && !strings.ContainsRune(",]}:", f.s[f.pos]) {
		f.pos++
	}
	return &yNode{Kind: yScalar, Line: f.line, Str: strings.TrimSpace(string(f.s[start:f.pos]))}, nil
}

func (f *flow) collection(closer rune) (*yNode, error) {
	n := &yNode{Kind: yList, Line: f.line}
	if closer == '}' {
		n = &yNode{Kind: yMap, Line: f.line, Map: map[string]*yNode{}}
	}
	f.pos++
	for {
		f.skipSpace()
		if f.pos >= len(f.s) {
			return nil, fmErr(f.line, "%c is not closed", closer)
		}
		if f.s[f.pos] == closer {
			f.pos++
			return n, nil
		}
		if closer == ']' {
			v, err := f.value()
			if err != nil {
				return nil, err
			}
			n.List = append(n.List, v)
		} else {
			k, err := f.value()
			if err != nil {
				return nil, err
			}
			if f.skipSpace(); k.Kind != yScalar || k.Str == "" || f.pos >= len(f.s) || f.s[f.pos] != ':' {
				return nil, fmErr(f.line, "{…} lacks \"key: value\"")
			}
			f.pos++
			v, err := f.value()
			if err != nil {
				return nil, err
			}
			if _, dup := n.Map[k.Str]; dup {
				return nil, fmErr(f.line, "%s is there twice", k.Str)
			}
			n.Keys = append(n.Keys, k.Str)
			n.Map[k.Str] = v
		}
		f.skipSpace()
		if f.pos < len(f.s) && f.s[f.pos] == ',' {
			f.pos++
			continue
		}
		if f.pos >= len(f.s) || f.s[f.pos] != closer {
			return nil, fmErr(f.line, "%c is not closed", closer)
		}
	}
}

// quoted reads "…" (with \" \\ \n) or '…' (with ”).
func (f *flow) quoted() (string, error) {
	q := f.s[f.pos]
	f.pos++
	var b strings.Builder
	for f.pos < len(f.s) {
		r := f.s[f.pos]
		f.pos++
		switch {
		case q == '\'' && r == '\'':
			if f.pos < len(f.s) && f.s[f.pos] == '\'' {
				b.WriteRune('\'')
				f.pos++
				continue
			}
			return b.String(), nil
		case q == '"' && r == '"':
			return b.String(), nil
		case q == '"' && r == '\\' && f.pos < len(f.s):
			e := f.s[f.pos]
			f.pos++
			switch e {
			case 'n':
				b.WriteRune('\n')
			case '"', '\\':
				b.WriteRune(e)
			default:
				return "", fmErr(f.line, "unknown character after \\: %c", e)
			}
		default:
			b.WriteRune(r)
		}
	}
	return "", fmErr(f.line, "quotation mark %c is not closed", q)
}
