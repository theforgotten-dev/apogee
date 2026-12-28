package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/airiclenz/apogee/internal/domain"
)

func TestPythonWriteGuard(t *testing.T) {
	root := tempRoot(t)
	path := filepath.Join(root, "game.py")
	original := "score = 0\n"

	for _, tc := range []struct {
		name string
		run  func(context.Context, domain.ToolCall) (domain.ToolResult, error)
	}{
		{"write_file", NewWriteFile(root).Execute},
		{"edit_existing_file", NewEditExistingFile(root).Execute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(original), 0644); err != nil {
				t.Fatal(err)
			}

			result, err := tc.run(context.Background(),
				callWith(t, "bad", map[string]any{
					"path": "game.py", "content": "def broken(:\n",
				}))

			if err != nil || !result.IsError {
				t.Fatalf("Invalid Python was not rejected: %v", result)
			}

			content, err := os.ReadFile(path)
			if err != nil || string(content) != original {
				t.Fatal("Original file was modified")
			}

			result, err = tc.run(context.Background(),
				callWith(t, "good", map[string]any{
					"path": "game.py", "content": "score = 1\n",
				}))

			if err != nil || result.IsError {
				t.Fatalf("Valid Python was rejected: %v", result)
			}

			content, err = os.ReadFile(path)
			if err != nil || string(content) != "score = 1\n" {
				t.Fatal("Valid content was not saved")
			}
		})
	}
}
