//go:build cgo

package validation

import (
	"errors"
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
)

func ValidatePythonStructure(source string) (Verdict, error) {
	if strings.TrimSpace(source) == "" {
		return Verdict{Reason: "Empty source code"}, nil
	}

	parser := sitter.NewParser()
	defer parser.Close()

	if err := parser.SetLanguage(
		sitter.NewLanguage(python.Language()),
	); err != nil {
		return Verdict{}, err
	}

	tree := parser.Parse([]byte(source), nil)
	if tree == nil {
		return Verdict{}, errors.New("Unable to parse source")
	}
	defer tree.Close()

	root := tree.RootNode()

	if root.HasError() {
		return Verdict{
			Valid: false,
			Reason: fmt.Sprintf(
				"Invalid Python syntax: %s", root.ToSexp(),
			),
		}, nil
	}

	if invalid := findEmptyPythonBlock(root); invalid != nil {
		return Verdict{Reason: fmt.Sprintf("Empty Python block at line %d", invalid.StartPosition().Row+1)}, nil
	}

	return Verdict{Valid: true}, nil
}

func findEmptyPythonBlock(node *sitter.Node) *sitter.Node {
	if node.Kind() == "block" {
		hasStatement := false

		for i := uint(0); i < node.NamedChildCount(); i++ {
			child := node.NamedChild(i)
			if child != nil && child.Kind() != "comment" {
				hasStatement = true
				break
			}
		}

		if !hasStatement {
			return node
		}
	}

	for i := uint(0); i < node.NamedChildCount(); i++ {
		if child := node.NamedChild(i); child != nil {
			if invalid := findEmptyPythonBlock(child); invalid != nil {
				return invalid
			}
		}
	}

	return nil
}
