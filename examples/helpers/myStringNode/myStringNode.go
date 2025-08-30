package myStringNode

import "github.com/lcucurachi/go-tree/node"

// This is your helper function that fixes down the type of the node and
// creates a root node
func NewStringRootNode() *node.Node[string] {
	// NOTICE here how I've assigned the ID of the root node to the same one
	// from the JSON data, this will allow me to simplify the linking operations
	return node.NewNode[string]("someRootValue", "root")
}

// This is your helper function that creates a string type node
func NewStringNode(id, title string) *node.Node[string] {
	return node.NewNode[string](id, title)
}
