package tree_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/lcucurachi/go-tree/v2"
)

// records returns n records forming a tree with 10 children per node, in
// reverse order so that every child appears before its parent.
func benchRecords(n int) []rec {
	out := make([]rec, n)
	for i := range n {
		parent := "root"
		if i > 0 {
			parent = fmt.Sprint((i - 1) / 10)
		}
		out[n-1-i] = rec{fmt.Sprint(i), parent, fmt.Sprint(i)}
	}
	return out
}

func BenchmarkBuild(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		records := benchRecords(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			for range b.N {
				if _, err := tree.Build("root", "root", records, recFn); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkFind(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 100_000} {
		tr, _ := tree.Build("root", "root", benchRecords(n), recFn)

		// Same tree without the index: Find has to walk the nodes.
		standalone, _ := tr.Remove("0")

		// Search for the node visited last, the worst case for a walk.
		var last string
		for node := range standalone.All() {
			last = node.ID()
		}

		b.Run(fmt.Sprintf("indexed/%d", n), func(b *testing.B) {
			tr, _ := tree.Build("root", "root", benchRecords(n), recFn)
			for range b.N {
				if tr.Find(last) == nil {
					b.Fatal("not found")
				}
			}
		})
		b.Run(fmt.Sprintf("standalone/%d", n), func(b *testing.B) {
			for range b.N {
				if standalone.Find(last) == nil {
					b.Fatal("not found")
				}
			}
		})
	}
}

func BenchmarkFprint(b *testing.B) {
	tr, _ := tree.Build("root", "root", benchRecords(100_000), recFn)
	for range b.N {
		_ = tr.Fprint(io.Discard)
	}
}
