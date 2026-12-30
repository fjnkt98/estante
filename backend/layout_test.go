package backend_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInternalLayout(t *testing.T) {
	internal := filepath.Join("internal")
	for _, layer := range []string{"domain", "usecase", "presentation", "repository"} {
		dir := filepath.Join(internal, layer)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Errorf("missing layer directory: backend/%s", filepath.ToSlash(dir))
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			sub := filepath.Join(dir, entry.Name())
			nested, err := os.ReadDir(sub)
			if err != nil {
				t.Errorf("read %s: %v", filepath.ToSlash(sub), err)
				continue
			}
			for _, child := range nested {
				if child.IsDir() {
					t.Errorf("layer directory is deeper than subdomain: backend/%s", filepath.ToSlash(filepath.Join(sub, child.Name())))
				}
			}
		}
	}
}
