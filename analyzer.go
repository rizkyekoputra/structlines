package structlines

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports keyed struct literals that put more than one field on a line. Each diagnostic
// carries a suggested fix that puts every field on its own line.
var Analyzer = &analysis.Analyzer{
	Name: "structlines",
	Doc:  "check that every keyed struct literal puts one field on each line",
	URL:  "https://github.com/rizkyekoputra/structlines",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		src, err := pass.ReadFile(pass.Fset.File(file.Pos()).Name())
		if err != nil {
			return nil, err
		}
		for _, f := range findings(pass.Fset, file, src, nil) {
			edits := make([]analysis.TextEdit, 0, len(f.edits))
			for _, e := range f.edits {
				edits = append(edits, analysis.TextEdit{
					Pos:     e.pos,
					End:     e.pos,
					NewText: []byte(e.text),
				})
			}
			pass.Report(analysis.Diagnostic{
				Pos:     f.lit.Lbrace,
				End:     f.lit.Rbrace + 1,
				Message: "put each struct field on its own line",
				SuggestedFixes: []analysis.SuggestedFix{{
					Message:   "Put each struct field on its own line",
					TextEdits: edits,
				}},
			})
		}
	}
	return nil, nil
}
