package tree_test

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lcucurachi/go-tree/v2"
)

// Build a small tree by hand with standalone nodes.
func ExampleNewNode() {
	root := tree.NewNode[string]("root", "root",
		tree.NewNode[string]("node1", "Node 1"),
		tree.NewNode("node2", "Node 2",
			tree.NewNode[string]("node2_1", "Node 2_1"),
			tree.NewNode[string]("node2_2", "Node 2_2"),
		),
		tree.NewNode[string]("node3", "Node 3"),
	)
	root.Print()
	// Output:
	// root
	// ├── Node 1
	// ├── Node 2
	// │   ├── Node 2_1
	// │   └── Node 2_2
	// └── Node 3
}

// Build a tree from unsorted records, for example parsed from JSON, where a
// child can appear before its parent.
func ExampleBuild() {
	type record struct {
		ID, ParentID, Title string
		Size                int
	}
	records := []record{
		{"a5263", "rootID", "MyProject", 0},
		{"s4763", "a3425", "Task 1", 10},
		{"a3425", "a5263", "Folder 2", 0},
		{"a1233", "a5263", "Folder 1", 0},
		{"d2354", "a3425", "Task 2", 20},
	}

	t, err := tree.Build("rootID", "root", records,
		func(r record) (id, parentID, title string, size int) {
			return r.ID, r.ParentID, r.Title, r.Size
		})
	if err != nil {
		panic(err)
	}

	t.Print()
	fmt.Println("Task 2 size:", t.Find("d2354").Data())
	// Output:
	// root
	// └── MyProject
	//     ├── Folder 2
	//     │   ├── Task 1
	//     │   └── Task 2
	//     └── Folder 1
	// Task 2 size: 20
}

// Add, move and remove nodes in a Tree.
func ExampleTree() {
	t := tree.New[string]("root", "root")
	t.Add("root", "docs", "docs", "")
	t.Add("root", "src", "src", "")
	t.Add("src", "readme", "README.md", "")

	if err := t.Move("readme", "docs"); err != nil {
		panic(err)
	}
	t.Print()

	// The root cannot be moved.
	err := t.Move("root", "docs")
	fmt.Println(errors.Is(err, tree.ErrIsRoot))
	// Output:
	// root
	// ├── docs
	// │   └── README.md
	// └── src
	// true
}

// Iterate over a subtree.
func ExampleNode_All() {
	t := tree.New[int]("root", "root")
	t.Add("root", "a", "A", 1)
	t.Add("a", "b", "B", 2)
	t.Add("root", "c", "C", 3)

	sum := 0
	for n := range t.Root().All() {
		sum += n.Data()
	}
	fmt.Println(sum)
	// Output: 6
}

// Sort the whole tree alphabetically before printing.
func ExampleNode_SortChildren() {
	t := tree.New[string]("root", "root")
	t.Add("root", "src", "src", "")
	t.Add("root", "docs", "docs", "")
	t.Add("src", "main", "main.go", "")
	t.Add("src", "api", "api.go", "")

	byTitle := func(a, b *tree.Node[string]) int { return strings.Compare(a.Title(), b.Title()) }
	for n := range t.Root().All() {
		n.SortChildren(byTitle)
	}
	t.Print()
	// Output:
	// root
	// ├── docs
	// └── src
	//     ├── api.go
	//     └── main.go
}

// Insert a node at a given position among its siblings.
func ExampleNode_InsertChild() {
	root := tree.NewNode[string]("root", "root",
		tree.NewNode[string]("a", "A"),
		tree.NewNode[string]("c", "C"),
	)
	if err := root.InsertChild(1, tree.NewNode[string]("b", "B")); err != nil {
		panic(err)
	}
	root.Print()
	// Output:
	// root
	// ├── A
	// ├── B
	// └── C
}
