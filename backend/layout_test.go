package backend_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInternalLayout(t *testing.T) {
	internal := filepath.Join("internal")
	for _, layer := range []string{"domain", "usecase", "presentation", "repository"} {
		dir := filepath.Join(internal, layer)
		entries, err := os.ReadDir(dir)
		require.NoError(t, err, "missing layer directory: backend/%s", filepath.ToSlash(dir))
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			sub := filepath.Join(dir, entry.Name())
			nested, err := os.ReadDir(sub)
			require.NoError(t, err)
			for _, child := range nested {
				assert.False(t, child.IsDir(), "layer directory is deeper than subdomain: backend/%s", filepath.ToSlash(filepath.Join(sub, child.Name())))
			}
		}
	}
}
