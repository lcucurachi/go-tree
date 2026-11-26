package tree_test

import (
	"fmt"

	tree "github.com/lcucurachi/go-tree"
)

// Build a tree from static data with NewNodeWithChildren.
func ExampleNewNodeWithChildren() {
	root := tree.NewNode[string]("root", "root")
	root.AddChild(tree.NewNode[string]("node1", "Node 1"))
	root.AddChild(tree.NewNodeWithChildren("node2", "Node 2", []*tree.Node[string]{
		tree.NewNode[string]("node2_1", "Node 2_1"),
		tree.NewNode[string]("node2_2", "Node 2_2"),
	}))
	root.AddChild(tree.NewNode[string]("node3", "Node 3"))

	root.Print()
	// Output:
	// root
	// ├── Node 1
	// ├── Node 2
	// │   ├── Node 2_1
	// │   └── Node 2_2
	// └── Node 3
}

// Build a tree from unsorted records (for example parsed from JSON), where a
// child can appear before its parent. Add every node under the root first,
// then link each one to its parent with MoveNodeParent.
func ExampleNode_MoveNodeParent() {
	type record struct{ ID, ParentID, Title string }
	records := []record{
		{"a5263", "rootID", "MyProject"},
		{"s4763", "a3425", "Task 1"},
		{"a3425", "a5263", "Folder 2"},
		{"a1233", "a5263", "Folder 1"},
		{"d2354", "a3425", "Task 2"},
	}

	// Give the root the ID your records use for "no parent".
	root := tree.NewNode[record]("rootID", "root")
	for _, r := range records {
		n := tree.NewNode[record](r.ID, r.Title)
		n.SetData(&r)
		root.AddChild(n)
	}
	for _, r := range records {
		if err := root.MoveNodeParent(r.ID, r.ParentID); err != nil {
			panic(err)
		}
	}

	root.Print()
	// Output:
	// root
	// └── MyProject
	//     ├── Folder 2
	//     │   ├── Task 1
	//     │   └── Task 2
	//     └── Folder 1
}

func ExampleNode_FindNode() {
	root := tree.NewNode[int]("root", "root")
	root.AddChild(tree.NewNodeWithChildren("a", "A", []*tree.Node[int]{
		tree.NewNode[int]("b", "B"),
	}))

	fmt.Println(root.FindNode("b").GetTitle())
	// Output: B
}
