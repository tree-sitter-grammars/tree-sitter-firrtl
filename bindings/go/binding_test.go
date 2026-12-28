package tree_sitter_firrtl_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_firrtl "github.com/tree-sitter-grammars/tree-sitter-firrtl/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_firrtl.Language())
	if language == nil {
		t.Errorf("Error loading FIRRTL grammar")
	}
}
