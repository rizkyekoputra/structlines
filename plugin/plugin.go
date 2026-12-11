// Package plugin registers structlines as a golangci-lint module plugin.
//
// Build a custom golangci-lint with `golangci-lint custom`, importing this package, then enable
// the linter under linters.settings.custom with type "module".
package plugin

import (
	"golang.org/x/tools/go/analysis"

	"github.com/golangci/plugin-module-register/register"

	"github.com/rizkyekoputra/structlines"
)

func init() {
	register.Plugin("structlines", New)
}

// New builds the plugin. structlines has no settings.
func New(_ any) (register.LinterPlugin, error) {
	return &linter{}, nil
}

type linter struct{}

func (*linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{structlines.Analyzer}, nil
}

func (*linter) GetLoadMode() string {
	return register.LoadModeSyntax
}
