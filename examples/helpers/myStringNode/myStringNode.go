package myStringNode

import tree "github.com/lcucurachi/go-tree"

// This is your helper function that fixes down the type of the node and
// creates a root node
func NewStringRootNode() *tree.Node[string] {
	// NOTICE here how I've assigned the ID of the root node to the same one
	// from the JSON data, this will allow me to simplify the linking operations
	return tree.NewNode[string]("someRootValue", "root")
}

// This is your helper function that creates a string type node
func NewStringNode(id, title string) *tree.Node[string] {
	return tree.NewNode[string](id, title)
}
