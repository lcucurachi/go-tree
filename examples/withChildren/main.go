package main

import (
	"github.com/lcucurachi/go-tree/v2"
)

// Simple case with static data: standalone nodes built by hand.

func main() {
	root := tree.NewNode[string]("root", "root",
		tree.NewNode[string]("node1", "Node 1"),
		tree.NewNode("node2", "Node 2",
			tree.NewNode[string]("node2_1", "Node 2_1"),
			tree.NewNode[string]("node2_2", "Node 2_2"),
		),
		tree.NewNode[string]("node3", "Node 3"),
		tree.NewNode[string]("node4", "Node 4"),
	)

	root.Print()

	// Output:
	// root
	// ├── Node 1
	// ├── Node 2
	// │   ├── Node 2_1
	// │   └── Node 2_2
	// ├── Node 3
	// └── Node 4
}
