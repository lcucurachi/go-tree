package myStringNode

import "github.com/lcucurachi/go-tree/v2"

// RootID is the parent ID your data uses for top-level items.
const RootID = "someRootValue"

// StringTree pins down the data type stored in the nodes for your project.
type StringTree = tree.Tree[string]

// NewStringTree creates an empty tree with your project's root node.
func NewStringTree() *StringTree {
	return tree.New[string](RootID, "root")
}
