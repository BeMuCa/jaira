// Package ticket implements the on-disk ticket format and store.
//
// The file format IS the API: tickets are hand-edited and read in git diffs, so
// writing one field must leave every other byte of the file untouched. That
// constraint rules out the obvious implementation (unmarshal into a struct,
// mutate, marshal back), and it also rules out re-printing a YAML AST — both
// silently renormalize quoting, key order, and comment alignment on fields the
// caller never asked to change.
//
// Instead, writes use the parser purely as a locator: it yields the line and
// column of the value being replaced, and the replacement is spliced into the
// original bytes. Everything outside the spliced span is preserved by
// construction rather than by the serializer's good behaviour.
package ticket

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

const delim = "---"

var (
	// ErrNoFrontmatter means the file does not open with a YAML frontmatter block.
	ErrNoFrontmatter = errors.New("ticket: file does not begin with '---'")
	// ErrUnterminated means the frontmatter block is never closed.
	ErrUnterminated = errors.New("ticket: frontmatter block is not terminated by '---'")
	// ErrUnsafeYAML means the frontmatter uses constructs this tool cannot
	// rewrite without risking corruption. Reported rather than mangled.
	ErrUnsafeYAML = errors.New("ticket: frontmatter uses YAML features jaira cannot safely rewrite")
)

// Doc is a ticket file split into the three zones that get different treatment:
// the opening delimiter, the frontmatter body (the only part YAML ever sees),
// and the markdown body (never parsed, only carried).
type Doc struct {
	open string          // "---\n", plus any leading BOM/whitespace exactly as found
	fm   string          // frontmatter body, always newline-terminated
	tail string          // closing delimiter line and everything after it
	set  map[string]bool // keys written or removed since the file was parsed

	// The frontmatter as it stood in the file and as repairCR mended it. Until
	// something is written the document is still that file, byte for byte: the
	// check for a file older than its ref compares them.
	read, mended string
}

// Written reports whether key was set or removed through this Doc since it was
// parsed, so a caller can tell a key its change wrote from one it left alone.
func (d *Doc) Written(key string) bool { return d.set[key] }

func (d *Doc) mark(key string) {
	if d.set == nil {
		d.set = map[string]bool{}
	}
	d.set[key] = true
}

// ParseDoc splits a ticket file into its zones without interpreting the YAML.
func ParseDoc(src []byte) (*Doc, error) {
	s := string(src)

	// Tolerate a UTF-8 BOM, which some editors add, without letting it break
	// the delimiter check or reappear in the wrong place on write.
	var bom string
	if strings.HasPrefix(s, "\ufeff") {
		bom, s = "\ufeff", strings.TrimPrefix(s, "\ufeff")
	}

	first, rest, ok := cutLine(s)
	if !ok || strings.TrimRight(first, " \t\r") != delim {
		return nil, ErrNoFrontmatter
	}
	// Preserve the opening line's exact ending. cutLine strips a trailing CR so
	// the delimiter compares equal on CRLF files, but dropping it on write would
	// be a byte-fidelity violation on the one line the whole format depends on.
	eol := "\n"
	if idx := strings.IndexByte(s, '\n'); idx > 0 && s[idx-1] == '\r' {
		eol = "\r\n"
	}

	// Find the closing delimiter: the first line that is exactly "---".
	offset := 0
	for {
		line, after, ok := cutLine(rest[offset:])
		if !ok && line == "" {
			return nil, ErrUnterminated
		}
		if strings.TrimRight(line, " \t\r") == delim {
			fm := repairCR(rest[:offset])
			return &Doc{
				open:   bom + first + eol,
				fm:     fm,
				tail:   rest[offset:],
				read:   rest[:offset],
				mended: fm,
			}, nil
		}
		if !ok {
			return nil, ErrUnterminated
		}
		offset += len(rest[offset:]) - len(after)
	}
}

// cutLine splits off the first line, returning it without its newline. ok is
// false when there was no newline (i.e. the final, unterminated line).
func cutLine(s string) (line, rest string, ok bool) {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSuffix(s[:i], "\r"), s[i+1:], true
	}
	return s, "", false
}

// String reassembles the file exactly.
func (d *Doc) String() string {
	fm := d.fm
	if fm == d.mended {
		fm = d.read
	}
	return d.open + fm + d.tail
}

// Bytes reassembles the file exactly.
func (d *Doc) Bytes() []byte { return []byte(d.String()) }

// Frontmatter returns the raw frontmatter zone, for callers that want to
// unmarshal it normally. Reads do not need byte fidelity, so unmarshalling here
// is safe; only writes must go through the splice path.
func (d *Doc) Frontmatter() string { return d.fm }

// Body returns the markdown body with the closing delimiter removed.
func (d *Doc) Body() string {
	_, rest, _ := cutLine(d.tail)
	return rest
}

// SetBody replaces the markdown body, leaving frontmatter untouched.
func (d *Doc) SetBody(body string) {
	line, _, _ := cutLine(d.tail)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	d.tail = line + "\n" + body
}

// Validate rejects frontmatter containing constructs the splice writer cannot
// safely round-trip. Anchors and aliases are the realistic hazard: a hand-edited
// ticket using them could be silently restructured by a naive rewrite, so the
// tool refuses to touch such a file rather than risking corruption (STORE-10).
func (d *Doc) Validate() error {
	f, err := d.Fields()
	if err != nil {
		return err
	}
	return f.validate()
}

// Fields is one parse of a frontmatter block. Reading many keys through it costs
// one parse where the same reads through Doc cost one each.
type Fields struct {
	root ast.Node                // nil for an empty frontmatter
	vals []*ast.MappingValueNode // nil when root is not a mapping
}

// Fields parses the frontmatter once. The result reads only; it does not follow
// later writes to the Doc.
func (d *Doc) Fields() (*Fields, error) {
	// The parser counts a line too many at a CR that stands alone and at the
	// CRLF behind a comment, and a write by its positions would hit another
	// field. It gets the same lines and columns without any CR.
	src := strings.ReplaceAll(lineEnd.ReplaceAllString(d.fm, "\n"), "\r", " ")
	f, err := parser.ParseBytes([]byte(src), parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("ticket: frontmatter is not valid YAML: %w", err)
	}
	if len(f.Docs) == 0 || f.Docs[0].Body == nil {
		return &Fields{}, nil
	}
	out := &Fields{root: f.Docs[0].Body}
	switch b := out.root.(type) {
	case *ast.MappingNode:
		out.vals = b.Values
	case *ast.MappingValueNode:
		out.vals = []*ast.MappingValueNode{b}
	}
	return out, nil
}

func (f *Fields) validate() error {
	if f.root == nil {
		return nil // empty frontmatter is structurally fine
	}
	switch f.root.(type) {
	case *ast.MappingNode, *ast.MappingValueNode:
	default:
		return fmt.Errorf("%w: root is %T, expected a mapping", ErrUnsafeYAML, f.root)
	}
	var bad string
	ast.Walk(visitorFunc(func(n ast.Node) ast.Visitor {
		switch n.(type) {
		case *ast.AnchorNode:
			bad = "anchor (&name)"
		case *ast.AliasNode:
			bad = "alias (*name)"
		case *ast.MergeKeyNode:
			bad = "merge key (<<)"
		}
		return nil
	}), f.root)
	if bad != "" {
		return fmt.Errorf("%w: found a YAML %s; edit the file by hand or remove it", ErrUnsafeYAML, bad)
	}
	return nil
}

func (f *Fields) find(key string) *ast.MappingValueNode {
	if f == nil {
		return nil
	}
	for _, v := range f.vals {
		if v.Key.GetToken().Value == key {
			return v
		}
	}
	return nil
}

// Has reports whether a top-level key is present.
func (f *Fields) Has(key string) bool { return f.find(key) != nil }

// Scalar reads a top-level scalar field, like Doc.Scalar.
func (f *Fields) Scalar(key string) (string, bool, error) {
	return scalarOf(key, f.find(key))
}

// List reads a top-level list field, like Doc.List.
func (f *Fields) List(key string) ([]string, error) {
	return listOf(key, f.find(key))
}

type visitorFunc func(ast.Node) ast.Visitor

func (v visitorFunc) Visit(n ast.Node) ast.Visitor {
	if r := v(n); r != nil {
		return r
	}
	return v
}

// topLevel parses the frontmatter for reading its top-level keys, refusing a
// head that is not a mapping.
func (d *Doc) topLevel() (*Fields, error) {
	f, err := d.Fields()
	if err != nil {
		return nil, err
	}
	if err := f.mappingErr(); err != nil {
		return nil, err
	}
	return f, nil
}

// mappingErr is the error a read of a key reports when the head is not a mapping.
func (f *Fields) mappingErr() error {
	switch f.root.(type) {
	case nil, *ast.MappingNode, *ast.MappingValueNode:
		return nil
	}
	return fmt.Errorf("%w: root is %T", ErrUnsafeYAML, f.root)
}

func (d *Doc) find(key string) (*ast.MappingValueNode, error) {
	f, err := d.topLevel()
	if err != nil {
		return nil, err
	}
	return f.find(key), nil
}

// Has reports whether a top-level key is present.
func (d *Doc) Has(key string) bool {
	v, err := d.find(key)
	return err == nil && v != nil
}

// Keys lists the top-level keys in source order.
func (d *Doc) Keys() []string {
	f, err := d.topLevel()
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(f.vals))
	for _, v := range f.vals {
		out = append(out, v.Key.GetToken().Value)
	}
	return out
}

// toLF stores a carriage return as the line break it means. Left in, YAML ends
// the line in the middle of the value, and every later write lands on the
// wrong line or is refused. Everything that puts a caller's text into a ticket
// goes through it: SetScalar, NewDoc, renderList, AppendNote, AddItem.
func toLF(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// lineEnd is one line end of a file, a doubly converted CR CR LF too.
var lineEnd = regexp.MustCompile(`\r+\n`)

// keyLine is the start of a top-level entry, up to its value.
var keyLine = regexp.MustCompile(`^[^\s:#"'-][^\s:]*: +`)

// repairCR mends the entries jaira up to 0.7.2 wrote with a carriage return
// inside the value: "a<CR>\nb" for a text with CRLF, a<CR>b for one with CR
// alone. Only what it can have written changes: a value with any of
// quotedChars in it was always quoted, as was one ending in CR. So line ends
// stay, CR CR LF too, and lists, block headers and a block's indented text.
func repairCR(fm string) string {
	if !strings.Contains(fm, "\r") {
		return fm
	}
	lines := strings.Split(fm, "\n")
	for i, line := range lines {
		text := strings.TrimRight(line, "\r")
		key := keyLine.FindString(text)
		if key == "" || !strings.Contains(text, "\r") {
			continue
		}
		n, err := scalarSourceLen(text[len(key):], "")
		if err != nil {
			continue // quoted over several lines
		}
		val, rest := text[len(key):len(key)+n], text[len(key)+n:]
		// A CR between value and comment belongs to neither.
		if c := strings.TrimLeft(rest, " \t\r"); strings.Contains(rest[:len(rest)-len(c)], "\r") {
			rest = " " + c
		}
		switch {
		case !strings.Contains(val, "\r"):
		case val[0] == '"':
			val = strings.ReplaceAll(strings.ReplaceAll(val, "\r"+`\n`, `\n`), "\r", `\n`)
		case val[0] == '\'':
			val = encodeScalar(toLF(strings.ReplaceAll(val[1:n-1], "''", "'")))
		case !strings.ContainsAny(val, quotedChars):
			val = encodeScalar(toLF(val))
		}
		lines[i] = key + val + rest + line[len(text):]
	}
	return strings.Join(lines, "\n")
}

// fieldName is what a key may look like. A key is written as it is, so one
// with a line break, a colon or a quote would write a line of its own, under
// whatever name it chose, past every check made on the name asked for.
var fieldName = regexp.MustCompile(`^[\p{L}\p{N}_][\p{L}\p{N}_.-]*$`)

func checkKey(key string) error {
	if !fieldName.MatchString(key) {
		return fmt.Errorf("ticket: %q is no field name", key)
	}
	return nil
}

// SetScalar sets a top-level scalar field. An existing value is spliced in
// place, preserving the line's indentation, quoting style and trailing comment.
// A missing key is appended at the end of the frontmatter.
func (d *Doc) SetScalar(key, val string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	d.mark(key)
	val = toLF(val)
	node, err := d.find(key)
	if err != nil {
		return err
	}
	if node == nil {
		if blockable(val) {
			d.appendBlock(renderBlock(key, val, "", ""))
		} else {
			d.appendLine(fmt.Sprintf("%s: %s", key, encodeScalar(val)))
		}
		return nil
	}

	switch node.Value.(type) {
	case *ast.SequenceNode, *ast.MappingNode, *ast.MappingValueNode:
		return fmt.Errorf("ticket: %q holds a collection, not a scalar", key)
	}

	_, wasBlock := node.Value.(*ast.LiteralNode)
	if blockable(val) || wasBlock {
		return d.setScalarWholeEntry(key, val, node)
	}

	tok := node.Value.GetToken()
	if tok == nil || tok.Position == nil {
		return fmt.Errorf("ticket: no source position for %q", key)
	}

	lines := strings.Split(d.fm, "\n")
	li := tok.Position.Line - 1
	if li < 0 || li >= len(lines) {
		return fmt.Errorf("ticket: %q reports line %d, outside the frontmatter", key, tok.Position.Line)
	}
	line := lines[li]
	col := tok.Position.Column - 1
	if col < 0 || col > len(line) {
		return fmt.Errorf("ticket: %q reports column %d, outside line %d", key, tok.Position.Column, tok.Position.Line)
	}

	oldLen, err := scalarSourceLen(line[col:], tok.Value)
	if err != nil {
		return fmt.Errorf("ticket: %q: %w", key, err)
	}

	lines[li] = line[:col] + encodeScalarLike(line[col:col+oldLen], val) + line[col+oldLen:]
	d.fm = strings.Join(lines, "\n")
	return nil
}

// setScalarWholeEntry replaces every source line an entry occupies, the same
// shape of edit SetList uses: either val or the existing node is a block, so
// the locator's line/column for the value token cannot describe a single
// splice point. It is used instead of the byte-column splice above whenever a
// block scalar is entering or leaving.
func (d *Doc) setScalarWholeEntry(key, val string, node *ast.MappingValueNode) error {
	keyTok := node.Key.GetToken()
	if keyTok == nil || keyTok.Position == nil {
		return fmt.Errorf("ticket: no source position for %q", key)
	}
	lines := strings.Split(d.fm, "\n")
	start := keyTok.Position.Line - 1
	if start < 0 || start >= len(lines) {
		return fmt.Errorf("ticket: %q reports line %d, outside the frontmatter", key, keyTok.Position.Line)
	}
	end := blockExtent(lines, start)
	if end >= len(lines) {
		return fmt.Errorf("ticket: %q spans lines %d-%d, outside the frontmatter", key, start+1, end+1)
	}

	indent := leadingSpace(lines[start])
	comment := trailingComment(lines[start])
	var replacement string
	if blockable(val) {
		replacement = renderBlock(key, val, indent, comment)
	} else {
		suffix := ""
		if comment != "" {
			suffix = " " + comment
		}
		replacement = indent + key + ": " + encodeScalar(val) + suffix
	}

	out := append([]string{}, lines[:start]...)
	out = append(out, strings.Split(replacement, "\n")...)
	out = append(out, lines[end+1:]...)
	d.fm = strings.Join(out, "\n")
	return nil
}

// Remove deletes a top-level key and every source line its value occupies. A
// key that is not there is no error: the caller wants it gone, and it is.
func (d *Doc) Remove(key string) error {
	d.mark(key)
	node, err := d.find(key)
	if err != nil || node == nil {
		return err
	}
	keyTok := node.Key.GetToken()
	if keyTok == nil || keyTok.Position == nil {
		return fmt.Errorf("ticket: no source position for %q", key)
	}
	lines := strings.Split(d.fm, "\n")
	start := keyTok.Position.Line - 1
	if start < 0 || start >= len(lines) {
		return fmt.Errorf("ticket: %q reports line %d, outside the frontmatter", key, keyTok.Position.Line)
	}
	end := max(blockExtent(lines, start), lastLine(node.Value)-1)
	if end >= len(lines) {
		return fmt.Errorf("ticket: %q spans lines %d-%d, outside the frontmatter", key, start+1, end+1)
	}
	d.fm = strings.Join(append(lines[:start:start], lines[end+1:]...), "\n")
	return nil
}

// entryLines is where key's entry sits in the frontmatter's lines: the key
// line and every line its value occupies, as Remove takes them away.
func (d *Doc) entryLines(key string) (lines []string, start, end int, err error) {
	node, err := d.find(key)
	if err != nil || node == nil {
		return nil, -1, -1, err
	}
	keyTok := node.Key.GetToken()
	if keyTok == nil || keyTok.Position == nil {
		return nil, -1, -1, fmt.Errorf("ticket: no source position for %q", key)
	}
	lines = strings.Split(d.fm, "\n")
	start = keyTok.Position.Line - 1
	if start < 0 || start >= len(lines) {
		return nil, -1, -1, fmt.Errorf("ticket: %q reports line %d, outside the frontmatter", key, keyTok.Position.Line)
	}
	end = max(blockExtent(lines, start), lastLine(node.Value)-1)
	if end >= len(lines) {
		return nil, -1, -1, fmt.Errorf("ticket: %q spans lines %d-%d, outside the frontmatter", key, start+1, end+1)
	}
	return lines, start, end, nil
}

// Entry is key's entry exactly as written — "key: value", or the key line
// and the block beneath it — and "" when the key is absent. It is how a field
// jaira never interprets is compared and carried over without being read.
func (d *Doc) Entry(key string) string {
	lines, start, end, err := d.entryLines(key)
	if err != nil || lines == nil {
		return ""
	}
	return strings.Join(lines[start:end+1], "\n")
}

// SetEntry replaces key's entry with entry, text Entry returned from another
// copy of the ticket. An empty entry removes the key, and an absent key gets
// the entry appended. A result that is no longer valid YAML is refused and
// the document left as it was.
func (d *Doc) SetEntry(key, entry string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	d.mark(key)
	if entry == "" {
		return d.Remove(key)
	}
	lines, start, end, err := d.entryLines(key)
	if err != nil {
		return err
	}
	old := d.fm
	if lines == nil {
		d.appendBlock(entry)
	} else {
		out := append([]string{}, lines[:start]...)
		out = append(out, strings.Split(entry, "\n")...)
		d.fm = strings.Join(append(out, lines[end+1:]...), "\n")
	}
	if _, err := d.Fields(); err != nil {
		d.fm = old
		return fmt.Errorf("ticket: %q: %w", key, err)
	}
	return nil
}

// scalarSourceLen measures how many bytes of src the scalar occupies, so the
// splice replaces exactly the value and not any trailing comment.
func scalarSourceLen(src, value string) (int, error) {
	if src == "" {
		return 0, errors.New("value position is at end of line")
	}
	switch src[0] {
	case '"', '\'':
		q := src[0]
		for i := 1; i < len(src); i++ {
			if src[i] == '\\' && q == '"' {
				i++
				continue
			}
			if src[i] == q {
				// Doubled single-quote is an escaped quote, not the end.
				if q == '\'' && i+1 < len(src) && src[i+1] == '\'' {
					i++
					continue
				}
				return i + 1, nil
			}
		}
		return 0, errors.New("unterminated quoted scalar")
	}
	if strings.HasPrefix(src, value) && value != "" {
		return len(value), nil
	}
	// Plain scalar: runs to a comment or end of line. A '#' only starts a
	// comment when preceded by whitespace.
	end := len(src)
	for i := 0; i < len(src); i++ {
		if src[i] == '#' && i > 0 && (src[i-1] == ' ' || src[i-1] == '\t') {
			end = i
			break
		}
	}
	return len(strings.TrimRight(src[:end], " \t\r")), nil
}

// encodeScalarLike keeps the original quoting style where possible, so a field
// written as "quoted" stays quoted and a bare field stays bare.
func encodeScalarLike(old, val string) string {
	// Single quotes have no escape for a line break: it would be read as a space.
	if len(old) >= 2 && !(old[0] == '\'' && strings.Contains(val, "\n")) {
		switch old[0] {
		case '"':
			return `"` + escapeDouble(val) + `"`
		case '\'':
			return `'` + strings.ReplaceAll(val, "'", "''") + `'`
		}
	}
	return encodeScalar(val)
}

// blockable reports whether v can be written as a YAML block literal without
// changing what it round-trips to. Anything failing these checks keeps the
// existing quoted-one-liner encoding, which is lossless — block form is only
// ever a readability improvement, never a change in what a value decodes to:
//
//  1. it must contain a newline, or there is nothing to gain from block form;
//  2. it must not end with two or more newlines — that needs keep-chomping
//     ("|+"), whose end is ambiguous to a reader and fragile under editors
//     that trim trailing blank lines;
//  3. no line may have trailing whitespace — block scalars preserve it, but
//     whitespace-trimming editors and pre-commit hooks do not, so the file
//     would round-trip differently on different machines;
//  4. no line may begin with a space or tab — an indented first content line
//     needs an explicit indentation indicator ("|2"), not worth supporting;
//  5. it must contain no '\r' and no control rune below 0x20 other than '\n'
//     — neither is representable in a block scalar without loss.
func blockable(v string) bool {
	if !strings.Contains(v, "\n") {
		return false
	}
	if strings.HasSuffix(v, "\n\n") {
		return false
	}
	if strings.ContainsRune(v, '\r') {
		return false
	}
	for _, line := range strings.Split(v, "\n") {
		if line != strings.TrimRight(line, " \t") {
			return false
		}
		if line != "" && (line[0] == ' ' || line[0] == '\t') {
			return false
		}
	}
	for _, r := range v {
		if r < 0x20 && r != '\n' {
			return false
		}
	}
	return true
}

// renderBlock returns the source lines for one frontmatter entry written as a
// block literal (no trailing newline), e.g. "context: |\n  first\n  second".
// The caller must already have established blockable(val).
func renderBlock(key, val, indent, comment string) string {
	chomp := "|" // val ends with exactly one '\n': clip.
	body := strings.TrimSuffix(val, "\n")
	if body == val {
		chomp = "|-" // no trailing '\n': strip.
	}
	suffix := ""
	if comment != "" {
		suffix = " " + comment
	}
	contentIndent := indent + "  "
	var b strings.Builder
	b.WriteString(indent + key + ": " + chomp + suffix)
	for _, line := range strings.Split(body, "\n") {
		b.WriteString("\n")
		if line != "" {
			// A blank line is written as genuinely empty, never as a line of
			// indent-only spaces, which would reintroduce trailing whitespace.
			b.WriteString(contentIndent + line)
		}
	}
	return b.String()
}

// blockExtent returns the 0-based index of the last source line the entry
// starting at lines[start] occupies. For an ordinary single-line entry this is
// start itself. For a block scalar, everything more indented than the key
// line, or blank, belongs to it — this is YAML's own block-scalar content
// rule, so it also correctly stops at a comment sitting at the next key's
// indentation rather than swallowing it.
func blockExtent(lines []string, start int) int {
	keyIndent := indentWidth(lines[start])
	end := start
	for i := start + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" || indentWidth(line) > keyIndent {
			end = i
			continue
		}
		break
	}
	// Walk back off any trailing blank lines so the frontmatter's own spacing
	// between entries is not swallowed into this one.
	for end > start && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	return end
}

// indentWidth counts a line's leading spaces.
func indentWidth(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// leadingSpace returns a line's leading spaces as a string, for splicing a
// replacement at the same indentation.
func leadingSpace(line string) string {
	return line[:indentWidth(line)]
}

// encodeScalar quotes only when a bare scalar would be ambiguous or invalid.
func encodeScalar(v string) string {
	if v == "" {
		return `""`
	}
	if needsQuoting(v) {
		return `"` + escapeDouble(v) + `"`
	}
	return v
}

// quotedChars are the characters no value is written bare with.
const quotedChars = ":#\n\"'{}[]&*!|>%@`,"

func needsQuoting(v string) bool {
	if strings.TrimSpace(v) != v {
		return true
	}
	if strings.ContainsAny(v, quotedChars) {
		return true
	}
	switch strings.ToLower(v) {
	case "true", "false", "null", "~", "yes", "no", "on", "off":
		return true
	}
	// Anything that would parse as a number must be quoted to stay a string.
	if isNumericLike(v) {
		return true
	}
	return false
}

func isNumericLike(v string) bool {
	seenDigit := false
	for i, r := range v {
		switch {
		case r >= '0' && r <= '9':
			seenDigit = true
		case r == '-' || r == '+':
			if i != 0 {
				return false
			}
		case r == '.' || r == 'e' || r == 'E':
			// allowed inside a number
		default:
			return false
		}
	}
	return seenDigit
}

func escapeDouble(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// SetRaw sets a field to a literal YAML scalar without quoting it. Used for
// values that are unambiguous by construction — booleans and RFC3339 timestamps
// — so tickets read idiomatically instead of carrying `ready: "false"`. Callers
// are responsible for passing something valid; anything user-supplied should go
// through SetScalar, which quotes defensively.
func (d *Doc) SetRaw(key, literal string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	d.mark(key)
	node, err := d.find(key)
	if err != nil {
		return err
	}
	if node == nil {
		d.appendLine(key + ": " + literal)
		return nil
	}
	switch node.Value.(type) {
	case *ast.SequenceNode, *ast.MappingNode, *ast.MappingValueNode:
		return fmt.Errorf("ticket: %q holds a collection, not a scalar", key)
	}
	tok := node.Value.GetToken()
	if tok == nil || tok.Position == nil {
		return fmt.Errorf("ticket: no source position for %q", key)
	}
	lines := strings.Split(d.fm, "\n")
	li := tok.Position.Line - 1
	if li < 0 || li >= len(lines) {
		return fmt.Errorf("ticket: %q reports line %d, outside the frontmatter", key, tok.Position.Line)
	}
	line := lines[li]
	col := tok.Position.Column - 1
	if col < 0 || col > len(line) {
		return fmt.Errorf("ticket: %q reports column %d, outside line %d", key, tok.Position.Column, tok.Position.Line)
	}
	oldLen, err := scalarSourceLen(line[col:], tok.Value)
	if err != nil {
		return fmt.Errorf("ticket: %q: %w", key, err)
	}
	lines[li] = line[:col] + literal + line[col+oldLen:]
	d.fm = strings.Join(lines, "\n")
	return nil
}

// SetList sets a top-level list field. The whole block for that key is replaced
// (it necessarily spans multiple lines), but no other key is disturbed. A
// trailing comment on the key line is carried over.
func (d *Doc) SetList(key string, items []string) error {
	if err := checkKey(key); err != nil {
		return err
	}
	d.mark(key)
	node, err := d.find(key)
	if err != nil {
		return err
	}
	if node == nil {
		d.appendBlock(renderList(key, items, ""))
		return nil
	}

	keyTok := node.Key.GetToken()
	if keyTok == nil || keyTok.Position == nil {
		return fmt.Errorf("ticket: no source position for %q", key)
	}
	start := keyTok.Position.Line - 1
	end := lastLine(node.Value) - 1
	if end < start {
		end = start
	}

	lines := strings.Split(d.fm, "\n")
	if start < 0 || end >= len(lines) {
		return fmt.Errorf("ticket: %q spans lines %d-%d, outside the frontmatter", key, start+1, end+1)
	}

	comment := trailingComment(lines[start])
	replacement := strings.Split(renderList(key, items, comment), "\n")

	out := append([]string{}, lines[:start]...)
	out = append(out, replacement...)
	out = append(out, lines[end+1:]...)
	d.fm = strings.Join(out, "\n")
	return nil
}

// List reads a top-level list field. Absent or empty yields nil.
func (d *Doc) List(key string) ([]string, error) {
	node, err := d.find(key)
	if err != nil {
		return nil, err
	}
	return listOf(key, node)
}

func listOf(key string, node *ast.MappingValueNode) ([]string, error) {
	if node == nil {
		return nil, nil
	}
	seq, ok := node.Value.(*ast.SequenceNode)
	if !ok {
		return nil, fmt.Errorf("ticket: %q is %T, not a list", key, node.Value)
	}
	out := make([]string, 0, len(seq.Values))
	for _, v := range seq.Values {
		out = append(out, v.GetToken().Value)
	}
	return out, nil
}

// Scalar reads a top-level scalar field.
func (d *Doc) Scalar(key string) (string, bool, error) {
	node, err := d.find(key)
	if err != nil {
		return "", false, err
	}
	return scalarOf(key, node)
}

func scalarOf(key string, node *ast.MappingValueNode) (string, bool, error) {
	if node == nil {
		return "", false, nil
	}
	switch v := node.Value.(type) {
	case *ast.SequenceNode, *ast.MappingNode, *ast.MappingValueNode:
		return "", false, fmt.Errorf("ticket: %q holds a collection, not a scalar", key)
	case *ast.NullNode:
		return "", true, nil
	case *ast.LiteralNode:
		// A block scalar's own token is its header ("|", ">-", "|-"...), not its
		// content — the block header is what GetToken() reports for both literal
		// and folded styles (goccy uses LiteralNode for both). The decoded
		// content lives on Value.Value instead; this is the one node type where
		// reading through the token is wrong.
		return v.Value.Value, true, nil
	}
	return node.Value.GetToken().Value, true, nil
}

func renderList(key string, items []string, comment string) string {
	suffix := ""
	if comment != "" {
		suffix = " " + comment
	}
	if len(items) == 0 {
		return key + ": []" + suffix
	}
	var b strings.Builder
	b.WriteString(key + ":" + suffix)
	for _, it := range items {
		b.WriteString("\n  - " + encodeScalar(toLF(it)))
	}
	return b.String()
}

// trailingComment extracts a '#' comment from a line, if any.
func trailingComment(line string) string {
	inS, inD := false, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\'':
			if !inD {
				inS = !inS
			}
		case '"':
			if !inS {
				inD = !inD
			}
		case '#':
			if !inS && !inD && i > 0 && (line[i-1] == ' ' || line[i-1] == '\t') {
				return strings.TrimRight(line[i:], " \t")
			}
		}
	}
	return ""
}

// lastLine finds the final source line a node occupies.
func lastLine(n ast.Node) int {
	max := 0
	if t := n.GetToken(); t != nil && t.Position != nil {
		max = t.Position.Line
	}
	if seq, ok := n.(*ast.SequenceNode); ok {
		for _, v := range seq.Values {
			if l := lastLine(v); l > max {
				max = l
			}
		}
	}
	return max
}

// appendLine adds a new key at the end of the frontmatter zone.
func (d *Doc) appendLine(line string) { d.appendBlock(line) }

func (d *Doc) appendBlock(block string) {
	if d.fm != "" && !strings.HasSuffix(d.fm, "\n") {
		d.fm += "\n"
	}
	// Keep a trailing blank line at the end of frontmatter as the last thing,
	// so appended keys land above it rather than after it.
	if strings.HasSuffix(d.fm, "\n\n") {
		d.fm = strings.TrimSuffix(d.fm, "\n") + block + "\n\n"
		return
	}
	d.fm += block + "\n"
}
