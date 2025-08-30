package main

import (
	"github.com/lcucurachi/go-tree/node"
)

// Simple case with static data

func main() {
	nodes := []*node.Node[string]{
		node.NewNode[string]("node1", "Node 1"),
		node.NewNodeWithChildren("node2", "Node 2", []*node.Node[string]{
			node.NewNode[string]("node2_1", "Node 2_1"),
			node.NewNode[string]("node2_2", "Node 2_2"),
		}),
		node.NewNode[string]("node3", "Node 3"),
		node.NewNode[string]("node4", "Node 4"),
	}

	rootNode := node.NewNode[string]("root", "root")

	// Create the nodes under the root node
	for _, node := range nodes {
		err := rootNode.AddChild(node)
		if err != nil {
			panic(err)
		}
	}

	rootNode.Print()

	// Output:
	// root
	// ├── Node 1
	// ├── Node 2
	// │   ├── Node 2_1
	// │   └── Node 2_2
	// ├── Node 3
	// └── Node 4
}
