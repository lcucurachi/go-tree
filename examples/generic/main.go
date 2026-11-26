package main

import (
	"fmt"

	"github.com/lcucurachi/go-tree/v2"
)

// This example builds a tree from unsorted data, as you would get it from an
// API or a file: a child can appear before its parent. tree.Build handles
// that in a single call, in linear time.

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
		{ID: "a5263", ParentID: "someRootValue", Title: "MyProject"},
		{ID: "s4763", ParentID: "a3425", Title: "Task 1"},
		{ID: "a3425", ParentID: "a5263", Title: "Folder 2"},
		{ID: "a1233", ParentID: "a5263", Title: "Folder 1"},
		{ID: "d2354", ParentID: "a3425", Title: "Task 2"},
	}

	// NOTICE here how the ID of the root node is the parent ID used by the
	// top-level records, so they are attached to the root automatically.
	t, err := tree.Build("someRootValue", "root", myJSONData,
		func(d yourDataFromJSON) (id, parentID, title string, data yourDataFromJSON) {
			return d.ID, d.ParentID, d.Title, d
		})
	if err != nil {
		panic(err)
	}

	t.Print()

	// Any node can be found instantly by ID, with its data.
	task := t.Find("d2354")
	fmt.Printf("%s is in %s\n", task.Title(), task.Parent().Title())

	// Output:
	// root
	// └── MyProject
	//     ├── Folder 2
	//     │   ├── Task 1
	//     │   └── Task 2
	//     └── Folder 1
	// Task 2 is in Folder 2
}
