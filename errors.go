package tree

import "errors"

// Errors returned by the package. Use [errors.Is] to check for them; the
// returned errors usually wrap one of these with the IDs involved.
var (
	ErrNilNode     = errors.New("tree: nil node")
	ErrNotFound    = errors.New("tree: node not found")
	ErrDuplicateID = errors.New("tree: duplicate node ID")
	ErrHasParent   = errors.New("tree: node already has a parent")
	ErrOtherTree   = errors.New("tree: node belongs to another tree")
	ErrIsRoot      = errors.New("tree: operation not allowed on the root of a tree")
	ErrCycle       = errors.New("tree: operation would create a cycle")
	ErrOutOfRange  = errors.New("tree: child position out of range")
)
