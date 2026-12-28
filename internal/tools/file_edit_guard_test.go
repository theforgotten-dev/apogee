package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPatchClosingGuard(t *testing.T) {
	root := tempRoot(t)
	path := filepath.Join(root, "game.txt")

	if err := os.WriteFile(path, []byte("original\n"), 0644); err != nil {
		t.Fatal(err)
	}

	patch := "*** Begin Patch\n*** Update File: game.txt\n@@\n-original\n+modified\n"
	tool := NewEditExistingFile(root)

	result, err := tool.Execute(context.Background(),
		callWith(t, "bad", map[string]any{
			"path": "game.txt", "content": patch,
		}))

	if err != nil || !result.IsError {
		t.Fatal("Incomplete patch was accepted")
	}

	content, err := os.ReadFile(path)
	if err != nil || string(content) != "original\n" {
		t.Fatal("Original file was corrupted")
	}

	result, err = tool.Execute(context.Background(),
		callWith(t, "good", map[string]any{
			"path": "game.txt", "content": patch + "*** End Patch\n",
		}))

	if err != nil || result.IsError {
		t.Fatalf("Complete patch was rejected: %v", result)
	}

	content, err = os.ReadFile(path)
	if err != nil || string(content) != "modified\n" {
		t.Fatal("Complete patch was not applied")
	}
}
