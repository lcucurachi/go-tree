package main

import "github.com/lcucurachi/go-tree/examples/helpers/myStringNode"

// This example showcases the use of a package that you can create if you wish
// to pin down the node datatype and root node id for a specific project.

// This is an example JSON object parsed from a JSON
type yourDataFromJSON struct {
	ID       string // The identifier
	ParentID string // The parent identifier
	Title    string // (Optional) A field that can be the title (or use the ID)
}

func main() {
	myJSONData := []yourDataFromJSON{
		{ID: "a5263", ParentID: myStringNode.RootID, Title: "MyProject"},
		{ID: "a3425", ParentID: "a5263", Title: "Folder 2"},
		{ID: "s4763", ParentID: "a3425", Title: "Task 1"},
		{ID: "a1233", ParentID: "a5263", Title: "Folder 1"},
		{ID: "d2354", ParentID: "a3425", Title: "Task 2"},
	}

	t := myStringNode.NewStringTree()

	// When parents always come before their children (sorted data), nodes
	// can be added one at a time. For unsorted data use tree.Build.
	for _, obj := range myJSONData {
		if _, err := t.Add(obj.ParentID, obj.ID, obj.Title, obj.ID); err != nil {
			panic(err)
		}
	}

	t.Print()

	// Output:
	// root
	// └── MyProject
	//     ├── Folder 2
	//     │   ├── Task 1
	//     │   └── Task 2
	//     └── Folder 1
}
