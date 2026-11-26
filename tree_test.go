package tree_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/lcucurachi/go-tree/v2"
)

type rec struct{ id, parent, title string }

func recFn(r rec) (string, string, string, int) { return r.id, r.parent, r.title, len(r.id) }

// sample is used by several tests. Children appear before their parents.
var sample = []rec{
	{"c1", "root", "children_1"},
	{"c2_1", "c2", "children_2_1"},
	{"c2_2_1", "c2_1", "children_2_2_1"},
	{"c2", "root", "children_2"},
	{"c2_2_2", "c2_1", "children_2_2_2"},
	{"c3", "root", "children_3"},
}

const sampleOut = `root
├── children_1
├── children_2
│   └── children_2_1
│       ├── children_2_2_1
│       └── children_2_2_2
└── children_3
`

func mustBuild(t *testing.T) *tree.Tree[int] {
	t.Helper()
	tr, err := tree.Build("root", "root", sample, recFn)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return tr
}

func eq[V comparable](t *testing.T, got, want V) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%v\nwant:\n%v", got, want)
	}
}

func isErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}

func TestBuild(t *testing.T) {
	tr := mustBuild(t)
	eq(t, tr.String(), sampleOut)
	eq(t, tr.Len(), 7)
	eq(t, tr.Find("c2_2_1").Data(), 6)
	eq(t, tr.Find("c2_2_1").Parent().ID(), "c2_1")
	eq(t, tr.Find("c2_2_1").Depth(), 3)
}

func TestBuildErrors(t *testing.T) {
	tests := []struct {
		name    string
		records []rec
		want    error
	}{
		{"duplicate", []rec{{"a", "root", "A"}, {"a", "root", "A"}}, tree.ErrDuplicateID},
		{"duplicate root", []rec{{"root", "root", "R"}}, tree.ErrDuplicateID},
		{"missing parent", []rec{{"a", "nope", "A"}}, tree.ErrNotFound},
		{"self parent", []rec{{"a", "a", "A"}}, tree.ErrCycle},
		{"cycle", []rec{{"x", "root", "X"}, {"a", "b", "A"}, {"b", "a", "B"}}, tree.ErrCycle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tr, err := tree.Build("root", "root", tc.records, recFn)
			isErr(t, err, tc.want)
			if tr != nil {
				t.Error("expected nil tree on error")
			}
		})
	}
}

func TestStandaloneNodes(t *testing.T) {
	root := tree.NewNode[string]("root", "root",
		tree.NewNode[string]("node1", "Node 1"),
		tree.NewNode("node2", "Node 2",
			tree.NewNode[string]("node2_1", "Node 2_1"),
			tree.NewNode[string]("node2_2", "Node 2_2"),
		),
	)
	eq(t, root.String(), "root\n├── Node 1\n└── Node 2\n    ├── Node 2_1\n    └── Node 2_2\n")
	eq(t, root.Find("node2_2").Title(), "Node 2_2")
	eq(t, root.Find("root"), root)
	eq(t, root.Find("node2").Find("node1"), (*tree.Node[string])(nil))
	eq(t, root.Tree(), (*tree.Tree[string])(nil))

	// Move a standalone root under another standalone node.
	other := tree.NewNode[string]("other", "Other")
	if err := other.MoveTo(root.Find("node1")); err != nil {
		t.Fatal(err)
	}
	eq(t, root.Find("other"), other)
}

func TestFind(t *testing.T) {
	tr := mustBuild(t)
	eq(t, tr.Find("root"), tr.Root())
	eq(t, tr.Find("missing"), (*tree.Node[int])(nil))

	c2 := tr.Find("c2")
	eq(t, c2.Find("c2_2_2").ID(), "c2_2_2")
	eq(t, c2.Find("c2"), c2)
	eq(t, c2.Find("c1"), (*tree.Node[int])(nil)) // in the tree, but not below c2
}

func TestAddChild(t *testing.T) {
	tr := mustBuild(t)
	root := tr.Root()

	sub := tree.NewNode[int]("new", "new", tree.NewNode[int]("new_1", "new_1"))
	if err := tr.Find("c3").AddChild(sub); err != nil {
		t.Fatal(err)
	}
	eq(t, tr.Len(), 9)
	eq(t, tr.Find("new_1").Tree(), tr)

	isErr(t, root.AddChild(nil), tree.ErrNilNode)
	isErr(t, root.AddChild(tr.Find("c2_1")), tree.ErrHasParent)
	isErr(t, root.AddChild(tree.New[int]("r2", "r2").Root()), tree.ErrOtherTree)
	isErr(t, tr.Find("c1").AddChild(root), tree.ErrCycle) // the tree's own root

	// Duplicate ID anywhere in the added subtree: nothing changes.
	dup := tree.NewNode[int]("ok", "ok", tree.NewNode[int]("c1", "dup"))
	isErr(t, root.AddChild(dup), tree.ErrDuplicateID)
	eq(t, tr.Find("ok"), (*tree.Node[int])(nil))
	eq(t, dup.Tree(), (*tree.Tree[int])(nil))

	// Standalone cycle: adding an ancestor below its descendant.
	a := tree.NewNode[int]("a", "a")
	b := tree.NewNode[int]("b", "b")
	_ = a.AddChild(b)
	isErr(t, b.AddChild(a), tree.ErrCycle)
	isErr(t, a.AddChild(a), tree.ErrCycle)
	isErr(t, a.AddChild(b), tree.ErrHasParent)
}

func TestMove(t *testing.T) {
	tr := mustBuild(t)

	if err := tr.Move("c2_1", "c3"); err != nil {
		t.Fatal(err)
	}
	eq(t, tr.String(), `root
├── children_1
├── children_2
└── children_3
    └── children_2_1
        ├── children_2_2_1
        └── children_2_2_2
`)
	eq(t, tr.Find("c2_2_1").Parent().Parent().ID(), "c3")

	// Moving to the current parent does nothing.
	if err := tr.Move("c2_1", "c3"); err != nil {
		t.Fatal(err)
	}
	eq(t, len(tr.Find("c3").Children()), 1)

	isErr(t, tr.Move("c3", "c2_2_1"), tree.ErrCycle) // under its own descendant
	isErr(t, tr.Move("c3", "c3"), tree.ErrCycle)
	isErr(t, tr.Move("root", "c1"), tree.ErrIsRoot)
	isErr(t, tr.Move("missing", "c1"), tree.ErrNotFound)
	isErr(t, tr.Move("c1", "missing"), tree.ErrNotFound)

	other := tree.New[int]("o", "o")
	isErr(t, tr.Find("c1").MoveTo(other.Root()), tree.ErrOtherTree)
}

func TestRemoveAndReAdd(t *testing.T) {
	tr := mustBuild(t)

	sub, err := tr.Remove("c2")
	if err != nil {
		t.Fatal(err)
	}
	eq(t, tr.Len(), 3) // root, c1, c3
	eq(t, tr.Find("c2_2_2"), (*tree.Node[int])(nil))
	eq(t, sub.Tree(), (*tree.Tree[int])(nil))
	eq(t, sub.Find("c2_2_2").Tree(), (*tree.Tree[int])(nil))
	eq(t, sub.Parent(), (*tree.Node[int])(nil))

	// The removed subtree can be added to another tree.
	other := tree.New[int]("o", "Other")
	if err := other.Root().AddChild(sub); err != nil {
		t.Fatal(err)
	}
	eq(t, other.Len(), 5)
	eq(t, other.Find("c2_2_2").Tree(), other)

	_, err = tr.Remove("root")
	isErr(t, err, tree.ErrIsRoot)
	_, err = tr.Remove("missing")
	isErr(t, err, tree.ErrNotFound)
}

func TestClearChildren(t *testing.T) {
	tr := mustBuild(t)
	c2_1 := tr.Find("c2_1")
	tr.Root().ClearChildren()
	eq(t, tr.Len(), 1)
	eq(t, tr.String(), "root\n")
	eq(t, c2_1.Tree(), (*tree.Tree[int])(nil))
	eq(t, c2_1.Parent().ID(), "c2") // subtrees stay intact
}

func TestChildrenIsACopy(t *testing.T) {
	tr := mustBuild(t)
	kids := tr.Root().Children()
	kids[0] = nil
	eq(t, tr.Root().Children()[0].ID(), "c1")
}

func TestAddAndData(t *testing.T) {
	tr := tree.New[string]("root", "root")
	n, err := tr.Add("root", "a", "A", "payload")
	if err != nil {
		t.Fatal(err)
	}
	eq(t, n.Data(), "payload")
	n.SetData("changed")
	n.SetTitle("A2")
	eq(t, tr.Find("a").Data(), "changed")
	eq(t, tr.String(), "root\n└── A2\n")

	_, err = tr.Add("root", "a", "dup", "")
	isErr(t, err, tree.ErrDuplicateID)
	_, err = tr.Add("missing", "b", "B", "")
	isErr(t, err, tree.ErrNotFound)
}

func TestAllOrder(t *testing.T) {
	tr := mustBuild(t)
	var ids []string
	for n := range tr.Root().All() {
		ids = append(ids, n.ID())
	}
	eq(t, strings.Join(ids, " "), "root c1 c2 c2_1 c2_2_1 c2_2_2 c3")

	// Stopping early works.
	count := 0
	for range tr.Root().All() {
		count++
		if count == 2 {
			break
		}
	}
	eq(t, count, 2)
}

func TestFprint(t *testing.T) {
	tr := mustBuild(t)
	var sb strings.Builder
	if err := tr.Fprint(&sb); err != nil {
		t.Fatal(err)
	}
	eq(t, sb.String(), sampleOut)
	eq(t, tr.Find("c2").String(), "children_2\n└── children_2_1\n    ├── children_2_2_1\n    └── children_2_2_2\n")
}

func TestDeepTree(t *testing.T) {
	// A single chain 100,000 levels deep must not overflow the stack.
	// (Printing it is skipped: the indentation alone would be ~20 GB.)
	const n = 100_000
	records := make([]rec, n)
	prev := "root"
	for i := range records {
		id := "n" + itoa(i)
		records[i] = rec{id, prev, id}
		prev = id
	}
	tr, err := tree.Build("root", "root", records, recFn)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, tr.Find(prev).Depth(), n)
	if !tr.Root().IsAncestorOf(tr.Find(prev)) {
		t.Error("root should be an ancestor of the deepest node")
	}
	count := 0
	for range tr.Root().All() {
		count++
	}
	eq(t, count, n+1)
	// The loop check walks 100,000 ancestors without trouble.
	isErr(t, tr.Move("n0", prev), tree.ErrCycle)
	if err := tr.Move(prev, "root"); err != nil {
		t.Fatal(err)
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

func TestInsertChild(t *testing.T) {
	tr := mustBuild(t)
	root := tr.Root()

	if err := root.InsertChild(0, tree.NewNode[int]("first", "first")); err != nil {
		t.Fatal(err)
	}
	if err := root.InsertChild(2, tree.NewNode[int]("middle", "middle")); err != nil {
		t.Fatal(err)
	}
	if err := root.InsertChild(5, tree.NewNode[int]("last", "last")); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, c := range root.Children() {
		ids = append(ids, c.ID())
	}
	eq(t, strings.Join(ids, " "), "first c1 middle c2 c3 last")
	eq(t, tr.Find("middle").Parent(), root)
	eq(t, tr.Len(), 10)

	isErr(t, root.InsertChild(-1, tree.NewNode[int]("x", "x")), tree.ErrOutOfRange)
	isErr(t, root.InsertChild(7, tree.NewNode[int]("x", "x")), tree.ErrOutOfRange)
	isErr(t, root.InsertChild(0, tree.NewNode[int]("c1", "dup")), tree.ErrDuplicateID)
	eq(t, len(root.Children()), 6) // nothing changed on error
}

func TestSortChildren(t *testing.T) {
	root := tree.NewNode[int]("root", "root",
		tree.NewNode("b", "B",
			tree.NewNode[int]("b2", "B2"),
			tree.NewNode[int]("b1", "B1"),
		),
		tree.NewNode[int]("c", "C"),
		tree.NewNode[int]("a", "A"),
	)
	byTitle := func(a, b *tree.Node[int]) int { return strings.Compare(a.Title(), b.Title()) }

	root.SortChildren(byTitle)
	eq(t, root.String(), "root\n├── A\n├── B\n│   ├── B2\n│   └── B1\n└── C\n")

	for n := range root.All() {
		n.SortChildren(byTitle)
	}
	eq(t, root.String(), "root\n├── A\n├── B\n│   ├── B1\n│   └── B2\n└── C\n")

	// Stable: equal elements keep their order.
	same := tree.NewNode[int]("r", "r",
		tree.NewNode[int]("x1", "X"), tree.NewNode[int]("x2", "X"), tree.NewNode[int]("x0", "W"))
	same.SortChildren(byTitle)
	var ids []string
	for _, c := range same.Children() {
		ids = append(ids, c.ID())
	}
	eq(t, strings.Join(ids, " "), "x0 x1 x2")
}
