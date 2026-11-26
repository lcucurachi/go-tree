package tree

import (
	"fmt"
	"iter"
	"slices"
)

// Node is a single element of a tree: it has an ID, a title shown when the
// tree is printed, optional data of type T, one parent and any number of
// children.
//
// A Node can be used on its own (a "standalone" node) or as part of a [Tree].
// Nodes in a Tree are indexed by ID, so lookups are O(1) and IDs are
// guaranteed to be unique. Standalone nodes work the same way, but lookups
// walk the subtree and duplicate IDs are not detected.
//
// Nodes are not safe for concurrent modification.
type Node[T any] struct {
	id       string
	title    string
	data     T
	parent   *Node[T]
	children []*Node[T]
	tree     *Tree[T] // nil for standalone nodes
}

// NewNode returns a standalone node with the given children attached.
// It panics if a child cannot be attached: it is nil, it already has a
// parent (including the same node passed twice) or it is the root of a
// [Tree]. Use [Node.AddChild] to get an error instead.
func NewNode[T any](id, title string, children ...*Node[T]) *Node[T] {
	n := &Node[T]{id: id, title: title}
	for _, c := range children {
		if err := n.AddChild(c); err != nil {
			panic(err)
		}
	}
	return n
}

// ID returns the node's identifier.
func (n *Node[T]) ID() string { return n.id }

// Title returns the text shown for the node when the tree is printed.
func (n *Node[T]) Title() string { return n.title }

// SetTitle changes the text shown for the node when the tree is printed.
func (n *Node[T]) SetTitle(title string) { n.title = title }

// Data returns the data linked to the node.
func (n *Node[T]) Data() T { return n.data }

// SetData links data to the node.
func (n *Node[T]) SetData(data T) { n.data = data }

// Parent returns the node's parent, or nil for a root node.
func (n *Node[T]) Parent() *Node[T] { return n.parent }

// Tree returns the [Tree] the node belongs to, or nil for a standalone node.
func (n *Node[T]) Tree() *Tree[T] { return n.tree }

// Children returns a copy of the node's children, in order.
// Changing the returned slice does not change the tree.
func (n *Node[T]) Children() []*Node[T] { return slices.Clone(n.children) }

// IsRoot reports whether the node has no parent.
func (n *Node[T]) IsRoot() bool { return n.parent == nil }

// Depth returns the number of ancestors of the node (0 for a root).
func (n *Node[T]) Depth() int {
	d := 0
	for p := n.parent; p != nil; p = p.parent {
		d++
	}
	return d
}

// IsAncestorOf reports whether n is a strict ancestor of other.
// It runs in O(depth of other).
func (n *Node[T]) IsAncestorOf(other *Node[T]) bool {
	if other == nil {
		return false
	}
	for p := other.parent; p != nil; p = p.parent {
		if p == n {
			return true
		}
	}
	return false
}

// AddChild appends child, together with its whole subtree, to n's children.
// It is the same as InsertChild(len(n.Children()), child).
func (n *Node[T]) AddChild(child *Node[T]) error {
	return n.InsertChild(len(n.children), child)
}

// InsertChild inserts child, together with its whole subtree, at position i
// of n's children (0 ≤ i ≤ number of children). Children from i onwards move
// one position later.
//
// child must be a root that does not belong to a [Tree] (for example a node
// returned by [NewNode] or by [Tree.Remove]). If n belongs to a Tree, every
// node of the subtree is added to the Tree's index, and an error wrapping
// [ErrDuplicateID] is returned if one of their IDs is already in use.
// On error nothing is changed.
func (n *Node[T]) InsertChild(i int, child *Node[T]) error {
	switch {
	case i < 0 || i > len(n.children):
		return fmt.Errorf("%w: %d (node %q has %d children)", ErrOutOfRange, i, n.id, len(n.children))
	case child == nil:
		return ErrNilNode
	case child.parent != nil:
		return fmt.Errorf("%w: %q", ErrHasParent, child.id)
	case child == n || child.IsAncestorOf(n):
		return fmt.Errorf("%w: %q is an ancestor of %q", ErrCycle, child.id, n.id)
	case child.tree != nil:
		return fmt.Errorf("%w: %q", ErrOtherTree, child.id)
	}
	if n.tree != nil {
		if err := n.tree.register(child); err != nil {
			return err
		}
	}
	child.parent = n
	n.children = slices.Insert(n.children, i, child)
	return nil
}

// SortChildren sorts n's direct children using cmp, which must return a
// negative number when a comes before b, a positive number when a comes
// after b and zero when their order does not matter. Children that compare
// equal keep their current order.
//
// To sort children by title:
//
//	n.SortChildren(func(a, b *tree.Node[T]) int { return strings.Compare(a.Title(), b.Title()) })
//
// To sort the whole subtree, call it on every node:
//
//	for m := range n.All() { m.SortChildren(cmp) }
func (n *Node[T]) SortChildren(cmp func(a, b *Node[T]) int) {
	slices.SortStableFunc(n.children, cmp)
}

// MoveTo detaches n from its current parent (if any) and appends it to
// newParent's children, keeping its subtree. It is O(depth + number of
// siblings).
//
// It fails if newParent is n or one of its descendants ([ErrCycle]), if n is
// the root of a [Tree] ([ErrIsRoot]), or if the two nodes belong to different
// Trees ([ErrOtherTree]). Moving a node to its current parent does nothing.
//
// A standalone node counts as being in a different Tree from a node of a
// Tree: to put a standalone node into a Tree, use [Node.AddChild] or
// [Node.InsertChild] instead.
func (n *Node[T]) MoveTo(newParent *Node[T]) error {
	switch {
	case newParent == nil:
		return ErrNilNode
	case n.tree != nil && n.parent == nil:
		return fmt.Errorf("%w: %q", ErrIsRoot, n.id)
	case n.tree != newParent.tree:
		return fmt.Errorf("%w: %q and %q", ErrOtherTree, n.id, newParent.id)
	case newParent == n || n.IsAncestorOf(newParent):
		return fmt.Errorf("%w: %q is an ancestor of %q", ErrCycle, n.id, newParent.id)
	case n.parent == newParent:
		return nil
	}
	if n.parent != nil {
		n.unlink()
	}
	n.parent = newParent
	newParent.children = append(newParent.children, n)
	return nil
}

// Detach removes n and its subtree from its parent. If n belonged to a
// [Tree], the subtree is removed from the Tree's index and becomes
// standalone. Detaching the root of a Tree returns [ErrIsRoot]; detaching a
// standalone root does nothing.
func (n *Node[T]) Detach() error {
	if n.parent == nil {
		if n.tree != nil {
			return fmt.Errorf("%w: %q", ErrIsRoot, n.id)
		}
		return nil
	}
	n.unlink()
	n.parent = nil
	if n.tree != nil {
		n.tree.unregister(n)
	}
	return nil
}

// ClearChildren detaches all of n's children (see [Node.Detach]).
func (n *Node[T]) ClearChildren() {
	for _, c := range n.children {
		c.parent = nil
		if c.tree != nil {
			c.tree.unregister(c)
		}
	}
	n.children = nil
}

// Find returns the node with the given ID in n's subtree (n included), or
// nil if there is none.
//
// For nodes in a [Tree] this is an O(1) index lookup plus an O(depth) check
// that the result is below n. For standalone nodes it walks the subtree.
func (n *Node[T]) Find(id string) *Node[T] {
	if n.tree != nil {
		m := n.tree.index[id]
		if m != nil && (m == n || n.IsAncestorOf(m)) {
			return m
		}
		return nil
	}
	for m := range n.All() {
		if m.id == id {
			return m
		}
	}
	return nil
}

// All returns an iterator over n and all its descendants, depth first,
// parents before children:
//
//	for node := range root.All() { ... }
func (n *Node[T]) All() iter.Seq[*Node[T]] {
	return func(yield func(*Node[T]) bool) {
		stack := []*Node[T]{n}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !yield(cur) {
				return
			}
			for i := len(cur.children) - 1; i >= 0; i-- {
				stack = append(stack, cur.children[i])
			}
		}
	}
}

// unlink removes n from its parent's children slice, keeping the order of
// the remaining children. It does not touch n.parent or the index.
func (n *Node[T]) unlink() {
	p := n.parent
	if i := slices.Index(p.children, n); i >= 0 {
		p.children = slices.Delete(p.children, i, i+1)
	}
}
