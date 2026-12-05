package scanner

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiscover(t *testing.T) {
	root := t.TempDir()

	files := []string{
		"deployment.yaml",
		"service.yml",
		"config.json",
		"README.md",
		"nested/worker.yaml",
	}

	for _, name := range files {
		path := filepath.Join(root, name)

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name      string
		recursive bool
		expected  []string
	}{
		{
			name:      "recursive discovery",
			recursive: true,
			expected: []string{
				"config.json",
				"deployment.yaml",
				"nested/worker.yaml",
				"service.yml",
			},
		},
		{
			name:      "non recursive discovery",
			recursive: false,
			expected: []string{
				"config.json",
				"deployment.yaml",
				"service.yml",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := Discover(root, DiscoveryOptions{
				Recursive: tt.recursive,
			})

			if err != nil {
				t.Fatal(err)
			}

			var relative []string

			for _, file := range actual {
				rel, err := filepath.Rel(root, file)
				if err != nil {
					t.Fatal(err)
				}

				relative = append(relative, filepath.ToSlash(rel))
			}

			if !reflect.DeepEqual(relative, tt.expected) {
				t.Fatalf(
					"expected %v, got %v",
					tt.expected,
					relative,
				)
			}
		})
	}
}
