package tree

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// Fprint writes the subtree starting at n to w, one node per line:
//
//	root
//	├── Node 1
//	│   └── Node 1_1
//	└── Node 2
//
// It runs in O(n) and does not use recursion, so very deep trees are fine.
func (n *Node[T]) Fprint(w io.Writer) error {
	bw := bufio.NewWriter(w)
	n.write(bw)
	return bw.Flush()
}

// Print writes the subtree starting at n to standard output. See [Node.Fprint].
func (n *Node[T]) Print() { _ = n.Fprint(os.Stdout) }

// String returns the subtree starting at n as printed by [Node.Fprint].
func (n *Node[T]) String() string {
	var sb strings.Builder
	n.write(&sb)
	return sb.String()
}

// Fprint writes the whole tree to w. See [Node.Fprint].
func (t *Tree[T]) Fprint(w io.Writer) error { return t.root.Fprint(w) }

// Print writes the whole tree to standard output. See [Node.Fprint].
func (t *Tree[T]) Print() { t.root.Print() }

// String returns the whole tree as printed by [Node.Fprint].
func (t *Tree[T]) String() string { return t.root.String() }

type stringWriter interface {
	WriteString(string) (int, error)
}

func (n *Node[T]) write(w stringWriter) {
	type frame struct {
		node   *Node[T]
		prefix string // drawn before the branch of this node
		last   bool   // last child of its parent
	}

	w.WriteString(n.title)
	w.WriteString("\n")

	stack := make([]frame, 0, len(n.children))
	pushChildren := func(p *Node[T], prefix string) {
		for i := len(p.children) - 1; i >= 0; i-- {
			stack = append(stack, frame{p.children[i], prefix, i == len(p.children)-1})
		}
	}
	pushChildren(n, "")

	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		branch, indent := "├── ", "│   "
		if f.last {
			branch, indent = "└── ", "    "
		}
		w.WriteString(f.prefix)
		w.WriteString(branch)
		w.WriteString(f.node.title)
		w.WriteString("\n")

		pushChildren(f.node, f.prefix+indent)
	}
}
