package main

import "github.com/lcucurachi/go-tree/examples/helpers/myStringNode"

// This example showcases the use of a package that you can create if you wish
// to pin down the node datatype and root node id for a specific project.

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

	rootNode := myStringNode.NewStringRootNode()

	// Create the nodes under the root node
	for _, obj := range myJSONData {
		node := myStringNode.NewStringNode(obj.ID, obj.Title)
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
