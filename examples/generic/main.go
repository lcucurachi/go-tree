package main

import (
	"github.com/lcucurachi/go-tree/node"
)

// This case works for both sorted and unsorted data.
//
// When your data is not sorted the MoveNodeParent method allows you to assign
// the parents of all nodes as long as all the nodes are present under the
// root node (inside the tree).

// This is an example JSON object parsed from a JSON
type yourDataFromJSON struct {
	ID       string // The identifier
	ParentID string // The parent identifier
	Title    string // (Optional) A field that can be the title (or use the ID)
	// Example of extra fields in your JSON
	// Field1   string
	// Field2   int
}

func main() {
	myJSONData := []yourDataFromJSON{
		{
			ID:       "a5263",
			ParentID: "someRootValue",
			Title:    "MyProject",
		},
		{
			ID:       "s4763",
			ParentID: "a3425",
			Title:    "Task 1",
		},
		{
			ID:       "a3425",
			ParentID: "a5263",
			Title:    "Folder 2",
		},
		{
			ID:       "a1233",
			ParentID: "a5263",
			Title:    "Folder 1",
		},
		{
			ID:       "d2354",
			ParentID: "a3425",
			Title:    "Task 2",
		},
	}

	// NOTICE here how I've assigned the ID of the root node to the same one
	// from the JSON data, this will allow me to simplify the linking operations
	rootNode := node.NewNode[string]("someRootValue", "root")

	// Create the nodes under the root node
	for _, obj := range myJSONData {
		node := node.NewNode[string](obj.ID, obj.Title)
		err := rootNode.AddChild(node)
		if err != nil {
			panic(err)
		}
	}

	// Create the links which will form the tree
	for _, obj := range myJSONData {
		err := rootNode.MoveNodeParent(obj.ID, obj.ParentID)
		if err != nil {
			panic(err)
		}
	}

	rootNode.Print()

	// Output:
	// root
	// └── MyProject
	//     ├── Folder 1
	//     └── Folder 2
	//         ├── Task 1
	//         └── Task 2
}
