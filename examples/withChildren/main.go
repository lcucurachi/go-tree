package main

import (
	tree "github.com/lcucurachi/go-tree"
)

// Simple case with static data

func main() {
	nodes := []*tree.Node[string]{
		tree.NewNode[string]("node1", "Node 1"),
		tree.NewNodeWithChildren("node2", "Node 2", []*tree.Node[string]{
			tree.NewNode[string]("node2_1", "Node 2_1"),
			tree.NewNode[string]("node2_2", "Node 2_2"),
		}),
		tree.NewNode[string]("node3", "Node 3"),
		tree.NewNode[string]("node4", "Node 4"),
	}

	rootNode := tree.NewNode[string]("root", "root")

	// Create the nodes under the root node
	for _, n := range nodes {
		err := rootNode.AddChild(n)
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
