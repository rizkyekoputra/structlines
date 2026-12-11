// Package structlines checks that every keyed struct literal puts one field on each line, and
// rewrites the ones that do not. gofmt keeps `T{A: 1, B: 2}` as written, and length-based
// formatters such as golines leave short literals alone, so nothing else enforces the rule.
package structlines

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
)

// Lines reports which line numbers of a file count as changed. A nil Lines means every line.
type Lines func(line int) bool

// posEdit inserts text at pos.
type posEdit struct {
	pos  token.Pos
	text string
	// first orders edits that share a position: a newline goes in before a comma.
	first bool
}

// finding is one literal that breaks the rule, with the insertions that fix it.
type finding struct {
	lit   *ast.CompositeLit
	edits []posEdit
}

// Check returns the line of every keyed struct literal that touches a changed line and has two
// fields on one line, or a field on the line of its opening or closing brace.
func Check(filename string, src []byte, changed Lines) ([]int, error) {
	fset, found, err := parse(filename, src, changed)
	if err != nil {
		return nil, err
	}
	var lines []int
	for _, f := range found {
		lines = append(lines, fset.Position(f.lit.Lbrace).Line)
	}
	return lines, nil
}

// Fix returns src with one field per line in every literal Check would report, formatted with
// gofmt. It returns src itself when there is nothing to fix.
func Fix(filename string, src []byte, changed Lines) ([]byte, error) {
	fset, found, err := parse(filename, src, changed)
	if err != nil || len(found) == 0 {
		return src, err
	}
	type edit struct {
		offset int
		text   string
		first  bool
	}
	var edits []edit
	for _, f := range found {
		for _, e := range f.edits {
			edits = append(edits, edit{
				offset: fset.Position(e.pos).Offset,
				text:   e.text,
				first:  e.first,
			})
		}
	}
	// Apply from the end so earlier offsets stay valid. At one offset the newline goes first,
	// so the comma ends up in front of it.
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].offset != edits[j].offset {
			return edits[i].offset > edits[j].offset
		}
		return edits[i].first && !edits[j].first
	})
	out := bytes.Clone(src)
	for _, e := range edits {
		out = append(out[:e.offset], append([]byte(e.text), out[e.offset:]...)...)
	}
	return format.Source(out)
}

func parse(filename string, src []byte, changed Lines) (*token.FileSet, []finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	return fset, findings(fset, file, src, changed), nil
}

// findings returns the literals of file that break the rule and touch a changed line. src is the
// content of file, as read by the parser.
func findings(fset *token.FileSet, file *ast.File, src []byte, changed Lines) []finding {
	var out []finding
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || !isKeyedStruct(lit) {
			return true
		}
		open := fset.Position(lit.Lbrace)
		closing := fset.Position(lit.Rbrace)
		if changed != nil && !anyLine(changed, open.Line, closing.Line) {
			return true
		}
		// The new lines get the indent of the line the literal starts on. gofmt corrects it for
		// nested literals, so a fixer that does not run gofmt still produces valid code.
		indent := lineIndent(src, open.Offset)
		var edits []posEdit
		prevLine := open.Line
		for _, elt := range lit.Elts {
			if fset.Position(elt.Pos()).Line == prevLine {
				edits = append(edits, posEdit{
					pos:   elt.Pos(),
					text:  "\n" + indent + "\t",
					first: true,
				})
			}
			prevLine = fset.Position(elt.End()).Line
		}
		if prevLine == closing.Line {
			last := lit.Elts[len(lit.Elts)-1]
			between := src[fset.Position(last.End()).Offset:closing.Offset]
			if !bytes.Contains(between, []byte(",")) {
				edits = append(edits, posEdit{
					pos:  last.End(),
					text: ",",
				})
			}
			edits = append(edits, posEdit{
				pos:   lit.Rbrace,
				text:  "\n" + indent,
				first: true,
			})
		}
		if len(edits) > 0 {
			out = append(out, finding{
				lit:   lit,
				edits: edits,
			})
		}
		return true
	})
	return out
}

// lineIndent returns the leading whitespace of the line that holds offset.
func lineIndent(src []byte, offset int) string {
	start := bytes.LastIndexByte(src[:offset], '\n') + 1
	end := start
	for end < len(src) && (src[end] == ' ' || src[end] == '\t') {
		end++
	}
	return string(src[start:end])
}

// isKeyedStruct is true for a literal with two or more fields, all written as `Name: value`.
// A map literal is skipped because its keys can be identifiers too.
func isKeyedStruct(lit *ast.CompositeLit) bool {
	if len(lit.Elts) < 2 {
		return false
	}
	if _, isMap := lit.Type.(*ast.MapType); isMap {
		return false
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		if _, ok := kv.Key.(*ast.Ident); !ok {
			return false
		}
	}
	return true
}

func anyLine(changed Lines, from, to int) bool {
	for l := from; l <= to; l++ {
		if changed(l) {
			return true
		}
	}
	return false
}
