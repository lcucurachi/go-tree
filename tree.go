// Package tree builds trees of nodes, links data to each node and prints a
// graphical representation of the tree:
//
//	root
//	└── MyProject
//	    ├── Folder 2
//	    │   ├── Task 1
//	    │   └── Task 2
//	    └── Folder 1
//
// Small trees can be built by hand from standalone [Node] values. For larger
// or data-driven trees use a [Tree], which indexes nodes by ID so that
// [Tree.Find] and [Tree.Move] do not have to walk the tree, and [Build],
// which builds a Tree from unsorted records in linear time.
package tree

import "fmt"

// Tree owns a root [Node] and an index of every node below it by ID.
// IDs are unique within a Tree.
//
// All changes made through [Node] methods on nodes of the Tree keep the index
// up to date, so nodes and Tree can be used interchangeably.
//
// Create a Tree with [New] or [Build]; the zero value is not usable.
//
// A Tree is not safe for concurrent modification.
type Tree[T any] struct {
	root  *Node[T]
	index map[string]*Node[T]
}

// New returns a Tree containing only a root node.
func New[T any](rootID, rootTitle string) *Tree[T] {
	t := &Tree[T]{index: make(map[string]*Node[T])}
	t.root = &Node[T]{id: rootID, title: rootTitle, tree: t}
	t.index[rootID] = t.root
	return t
}

// Root returns the root node of the tree.
func (t *Tree[T]) Root() *Node[T] { return t.root }

// Len returns the number of nodes in the tree, root included.
func (t *Tree[T]) Len() int { return len(t.index) }

// Find returns the node with the given ID, or nil. It runs in O(1).
func (t *Tree[T]) Find(id string) *Node[T] { return t.index[id] }

// Add creates a node and appends it to the children of the node parentID.
func (t *Tree[T]) Add(parentID, id, title string, data T) (*Node[T], error) {
	parent := t.index[parentID]
	if parent == nil {
		return nil, fmt.Errorf("%w: parent %q", ErrNotFound, parentID)
	}
	n := &Node[T]{id: id, title: title, data: data}
	if err := parent.AddChild(n); err != nil {
		return nil, err
	}
	return n, nil
}

// Move makes the node id a child of the node newParentID. See [Node.MoveTo].
func (t *Tree[T]) Move(id, newParentID string) error {
	n := t.index[id]
	if n == nil {
		return fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	p := t.index[newParentID]
	if p == nil {
		return fmt.Errorf("%w: parent %q", ErrNotFound, newParentID)
	}
	return n.MoveTo(p)
}

// Remove detaches the node id and its subtree from the tree and returns it
// as a standalone node, which can be added elsewhere. See [Node.Detach].
func (t *Tree[T]) Remove(id string) (*Node[T], error) {
	n := t.index[id]
	if n == nil {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if err := n.Detach(); err != nil {
		return nil, err
	}
	return n, nil
}

// Build creates a Tree from records in any order, for example rows parsed
// from JSON where a child can appear before its parent. fn extracts from each
// record its ID, its parent's ID, its title and the data to store.
//
// Records whose parent ID is rootID become children of the root. Children
// keep the order in which they appear in records. Build runs in O(n) and
// fails, without returning a partial tree, if an ID appears twice
// ([ErrDuplicateID]), a parent ID does not exist ([ErrNotFound]) or the
// records contain a cycle ([ErrCycle]).
func Build[R, T any](
	rootID, rootTitle string,
	records []R,
	fn func(R) (id, parentID, title string, data T),
) (*Tree[T], error) {
	t := New[T](rootID, rootTitle)
	parents := make([]string, len(records))
	nodes := make([]*Node[T], len(records))

	// Pass 1: create every node.
	for i, r := range records {
		id, parentID, title, data := fn(r)
		if _, dup := t.index[id]; dup {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateID, id)
		}
		n := &Node[T]{id: id, title: title, data: data, tree: t}
		t.index[id] = n
		nodes[i], parents[i] = n, parentID
	}

	// Pass 2: link each node to its parent.
	for i, n := range nodes {
		p := t.index[parents[i]]
		if p == nil {
			return nil, fmt.Errorf("%w: parent %q of %q", ErrNotFound, parents[i], n.id)
		}
		if p == n {
			return nil, fmt.Errorf("%w: %q is its own parent", ErrCycle, n.id)
		}
		n.parent = p
		p.children = append(p.children, n)
	}

	// Every node has exactly one parent, so any node not reachable from the
	// root is part of a cycle.
	reached := make(map[*Node[T]]bool, len(t.index))
	for n := range t.root.All() {
		reached[n] = true
	}
	if len(reached) != len(t.index) {
		for _, n := range nodes {
			if !reached[n] {
				return nil, fmt.Errorf("%w: %q is not connected to the root", ErrCycle, n.id)
			}
		}
	}
	return t, nil
}

// register adds every node of the standalone subtree sub to the index.
// It checks all IDs first so that nothing changes on error.
func (t *Tree[T]) register(sub *Node[T]) error {
	seen := make(map[string]bool)
	for n := range sub.All() {
		if _, dup := t.index[n.id]; dup || seen[n.id] {
			return fmt.Errorf("%w: %q", ErrDuplicateID, n.id)
		}
		seen[n.id] = true
	}
	for n := range sub.All() {
		n.tree = t
		t.index[n.id] = n
	}
	return nil
}

// unregister removes every node of sub from the index and makes them
// standalone.
func (t *Tree[T]) unregister(sub *Node[T]) {
	for n := range sub.All() {
		delete(t.index, n.id)
		n.tree = nil
	}
}
