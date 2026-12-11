package structlines_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rizkyekoputra/structlines"
)

func TestFix(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		changed structlines.Lines
		want    string
		flagged []int
	}{
		{
			name:    "two fields on one line",
			src:     "package p\n\nvar x = T{A: 1, B: 2}\n",
			want:    "package p\n\nvar x = T{\n\tA: 1,\n\tB: 2,\n}\n",
			flagged: []int{3},
		},
		{
			name: "fields already one per line",
			src:  "package p\n\nvar x = T{\n\tA: 1,\n\tB: 2,\n}\n",
			want: "package p\n\nvar x = T{\n\tA: 1,\n\tB: 2,\n}\n",
		},
		{
			name:    "first field on the brace line and last on the closing line",
			src:     "package p\n\nvar x = T{A: 1,\n\tB: 2}\n",
			want:    "package p\n\nvar x = T{\n\tA: 1,\n\tB: 2,\n}\n",
			flagged: []int{3},
		},
		{
			name: "single field is left alone",
			src:  "package p\n\nvar x = T{A: 1}\n",
			want: "package p\n\nvar x = T{A: 1}\n",
		},
		{
			name: "map and slice literals are left alone",
			src:  "package p\n\nvar m = map[string]int{ka: 1, kb: 2}\nvar s = []int{1, 2}\n",
			want: "package p\n\nvar m = map[string]int{ka: 1, kb: 2}\nvar s = []int{1, 2}\n",
		},
		{
			name:    "nested literal",
			src:     "package p\n\nvar x = T{A: 1, B: U{C: 2, D: 3}}\n",
			want:    "package p\n\nvar x = T{\n\tA: 1,\n\tB: U{\n\t\tC: 2,\n\t\tD: 3,\n\t},\n}\n",
			flagged: []int{3, 3},
		},
		{
			name:    "unchanged lines are not touched",
			src:     "package p\n\nvar x = T{A: 1, B: 2}\nvar y = T{A: 1, B: 2}\n",
			changed: func(line int) bool { return line == 4 },
			want:    "package p\n\nvar x = T{A: 1, B: 2}\nvar y = T{\n\tA: 1,\n\tB: 2,\n}\n",
			flagged: []int{4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := structlines.Fix("x.go", []byte(tt.src), tt.changed)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))

			flagged, err := structlines.Check("x.go", []byte(tt.src), tt.changed)
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.flagged, flagged)
		})
	}
}
