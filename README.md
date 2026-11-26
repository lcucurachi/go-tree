## 🚀 Go-Tree - A simple tree library with visualisation capabilities
[![Go Reference](https://pkg.go.dev/badge/github.com/lcucurachi/go-tree/v2.svg)](https://pkg.go.dev/github.com/lcucurachi/go-tree/v2)
[![Go Version](https://img.shields.io/badge/go-1.23%2B-blue)](https://golang.org/)
[![Version](https://img.shields.io/github/v/tag/lcucurachi/go-tree?sort=semver&label=version&style=flat-square)](https://github.com/lcucurachi/go-tree/tags)
[![License](https://img.shields.io/github/license/lcucurachi/go-tree)](LICENSE)

<p align="center">
  <img src="assets/tree-output.png" alt="A tree printed by go-tree in the terminal" width="468">
</p>

Build trees from your data, find and move nodes instantly, and print them in
your terminal.

## ✨ Features
- **Unsorted data in one call:** `tree.Build()` builds the tree even when children
  come before their parents, in linear time.
- **Instant lookups:** every node is indexed by ID, so `Find()` is O(1) even with
  100,000+ nodes.
- **Safe changes:** add, insert, move, remove and sort nodes. Duplicate IDs, missing
  parents and cycles are rejected with clear errors.
- **Any data:** nodes are generic, so they can hold any type you like.
- **Printing:** to the terminal, to a string or to any `io.Writer`.
- **Iteration:** walk a tree with `for n := range root.All()`.
- **No dependencies:** only the Go standard library.

## ❓ Why
The idea to build this library came from the necessity to graphically visualise data
that can be represented in a tree structure and analyse it visually. For example:

- You have an API that returns a JSON with a tree like structure and you want to
  easily visualise and map this data to understand what the structure looks like.
- You are parsing data that is in a random order (parents are not sorted) and you want
  to build a tree of the data so the structure of the data can be visualised on screen.

## ⚡ Installation

* With `go get`:

```bash
go get github.com/lcucurachi/go-tree/v2
```

* Then import it as:

```go
import "github.com/lcucurachi/go-tree/v2"
```

## 🛠️ Basic Example
Pick the case that matches your data. The root node needs a distinct id and title
(root and root is okay).

### Case 1: Unsorted Data
If your data is unsorted (from an API, a file, a database) a child can appear before its
parent. `tree.Build()` creates the whole tree in one call and handles this for you.
Errors can be checked with `errors.Is`, for example `errors.Is(err, tree.ErrCycle)`.

```go
type item struct{ ID, ParentID, Title string }

items := []item{
	{"t1", "f2", "Task 1"},
	{"p1", "root", "MyProject"},
	{"f2", "p1", "Folder 2"},
	{"f1", "p1", "Folder 1"},
}

t, err := tree.Build("root", "root", items,
	func(i item) (id, parentID, title string, data item) {
		return i.ID, i.ParentID, i.Title, i
	})
if err != nil {
	log.Fatal(err)
}
t.Print()
// root
// └── MyProject
//     ├── Folder 2
//     │   └── Task 1
//     └── Folder 1

task := t.Find("t1")            // instant lookup by ID
fmt.Println(task.Data().Title)  // the data you stored
err = t.Move("t1", "f1")        // move a node (and its subtree)
```

### Case 2: Sorted Data
If parents always come before their children, create a `Tree` with `tree.New()` and add
the nodes one at a time with `Add()`.

```go
t := tree.New[string]("root", "root")
t.Add("root", "docs", "docs", "")
t.Add("docs", "readme", "README.md", "")
t.Print()
```

New children go at the end. Use `InsertChild(i, node)` to put one at a given
position, or `SortChildren(cmp)` to reorder them, for example alphabetically:

```go
byTitle := func(a, b *tree.Node[string]) int { return strings.Compare(a.Title(), b.Title()) }
for n := range t.Root().All() {
	n.SortChildren(byTitle) // sorts the whole tree
}
```

### Standalone nodes
`NewNode()` creates nodes outside a `Tree`. They're handy for building a subtree
and attaching it with `AddChild()` or `InsertChild()`; the new nodes are indexed
automatically.

```go
sub := tree.NewNode[string]("tests", "tests",
	tree.NewNode[string]("unit", "unit"),
)
err := t.Root().AddChild(sub)
```

More examples are in the `examples` folder and on [pkg.go.dev](https://pkg.go.dev/github.com/lcucurachi/go-tree/v2).

## 📈 Performance

| Operation | v1 | v2 |
|---|---|---|
| Build 10,000 unsorted nodes | ≈ 1.4 s | ≈ 3 ms |
| Find by ID | O(n) | O(1) |

## 🧪 Tests

```bash
go test ./...                          # run the tests
go test -cover ./...                   # with coverage
go test -run=NONE -bench=. -benchmem   # run only the benchmarks
```

`-run=NONE` skips the normal tests, `-bench=.` runs every benchmark and `-benchmem`
also reports memory use. To try the examples: `cd examples` then `go run ./generic`.

## 💡 TODO
- Safe concurrent access to a `Tree` (today it must not be modified from several
  goroutines at once).

## Contributions
All contributions are welcome, whether it's bug reports, feature requests, or pull requests.
