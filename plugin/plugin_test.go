package plugin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"

	"github.com/rizkyekoputra/structlines"
	"github.com/rizkyekoputra/structlines/plugin"
)

func TestNew(t *testing.T) {
	p, err := plugin.New(nil)
	require.NoError(t, err)

	analyzers, err := p.BuildAnalyzers()
	require.NoError(t, err)
	assert.Equal(t, []*analysis.Analyzer{structlines.Analyzer}, analyzers)
}
