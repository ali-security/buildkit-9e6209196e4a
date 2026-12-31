package llb

import (
	"context"
	"testing"

	"github.com/moby/buildkit/solver/pb"
	"github.com/stretchr/testify/require"
)

func TestGitSubdirNormalized(t *testing.T) {
	t.Parallel()

	tests := []struct {
		ref      string
		expected string
	}{
		{
			ref:      "main",
			expected: "git://github.com/user/repo.git#main",
		},
		{
			ref:      "main:mydir/mysubdir",
			expected: "git://github.com/user/repo.git#main:mydir/mysubdir",
		},
		{
			ref:      "main:mydir/mysubdir/",
			expected: "git://github.com/user/repo.git#main:mydir/mysubdir",
		},
		{
			ref:      "main:../../escape",
			expected: "git://github.com/user/repo.git#main:escape",
		},
		{
			ref:      "main:dir/../../escape",
			expected: "git://github.com/user/repo.git#main:escape",
		},
		{
			ref:      "main:/absolute/path",
			expected: "git://github.com/user/repo.git#main:absolute/path",
		},
		{
			ref:      ":../../escape",
			expected: "git://github.com/user/repo.git#:escape",
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.ref, func(t *testing.T) {
			t.Parallel()

			st := Git("https://github.com/user/repo.git", tt.ref)
			def, err := st.Marshal(context.TODO())
			require.NoError(t, err)

			m, arr := parseDef(t, def.Def)
			dgst, idx := last(t, arr)
			require.Equal(t, 0, idx)

			src, ok := m[dgst].Op.(*pb.Op_Source)
			require.True(t, ok)
			require.Equal(t, tt.expected, src.Source.GetIdentifier())
		})
	}
}
