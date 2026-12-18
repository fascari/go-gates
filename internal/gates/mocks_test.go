package gates

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGeneratesMocks_ShouldReadWhereAProjectConfiguresAGenerator(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{
			name: "should be false when the project configures no generator and runs another tool",
			files: map[string]string{
				"go.mod":      "module example.com/x\n",
				"pkg/kind.go": "package pkg\n\n//go:generate stringer -type=Kind\n",
			},
			want: false,
		},
		{
			name: "should be true when the project has a mockery config",
			files: map[string]string{
				"go.mod":       "module example.com/x\n",
				".mockery.yml": "all: true\n",
			},
			want: true,
		},
		{
			name: "should be true when go.mod requires a mock generator",
			files: map[string]string{
				"go.mod": "module example.com/x\n\nrequire go.uber.org/mock v0.5.0\n",
			},
			want: true,
		},
		{
			name: "should be true when a file runs a generator through go generate",
			files: map[string]string{
				"go.mod":      "module example.com/x\n",
				"pkg/repo.go": "package pkg\n\n//go:generate mockgen -source=repo.go -destination=mocks/repo.go\n",
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for name, text := range tt.files {
				writeFile(t, filepath.Join(root, name), text)
			}

			got, err := generatesMocks(root)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
