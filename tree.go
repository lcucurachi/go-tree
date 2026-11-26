// Package tree lets you build a tree of nodes, link data to each node
// and print a graphical representation of the tree to stdout or to a string.
//
// Create nodes with [NewNode] or [NewNodeWithChildren], link them with
// [Node.AddChild] and [Node.MoveNodeParent], then call [Node.Print].
package tree

import (
	"errors"
	"fmt"
	"strings"
)

// Main node entity - A root node is always the one at the top
// Note: I did not feel necessary to abstract a tree entity separately
// as a tree entity is simply a node without a parent
type Node[T any] struct {
	id       string     // This can be random or specific to a data model
	title    string     // This is what you see when you print the tree
	data     *T         // The data you want to link, can be nil
	children []*Node[T] // The sub-nodes
}

// Generic constructor
func NewNode[T any](id, title string) *Node[T] {
	return &Node[T]{
		id:       id,
		title:    title,
		children: []*Node[T]{},
	}
}

// Generic constructor with children
func NewNodeWithChildren[T any](id, title string, children []*Node[T]) *Node[T] {
	return &Node[T]{
		id:       id,
		title:    title,
		children: children,
	}
}

func (n *Node[T]) GetTitle() string {
	return n.title
}

func (n *Node[T]) GetID() string {
	return n.id
}

// Adds a child to the current node
func (n *Node[T]) AddChild(childNode *Node[T]) error {
	if childNode == nil {
		return errors.New("error, nil child not allowed")
	}
	n.children = append(n.children, childNode)
	return nil
}

// Returns all the children under the current node
func (n *Node[T]) GetChildren() []*Node[T] {
	return n.children
}

// Removes all the children under the current node
func (n *Node[T]) ClearChildren() {
	n.children = []*Node[T]{}
}

// Returns the data from the current node
// Note: can return nil values
func (n *Node[T]) GetData() *T {
	return n.data
}

// Set the data you want to the current node
// Note: accepts nil values
func (n *Node[T]) SetData(data *T) {
	n.data = data
}

// Returns the node by searching it under children of the current node
// Note: this is best called on the root node unless you know what you're doing
func (n *Node[T]) FindNode(nodeID string) *Node[T] {
	matchNode, _ := recurseNodeTree(n, nodeID)
	return matchNode
}

// Changes the parent of a node by searching it under the children of the current node
// Note: this is best called on the root node unless you know what you're doing
func (n *Node[T]) MoveNodeParent(childID, parentID string) error {
	// Search for the node and the parent
	childNode, currentParentNode := recurseNodeTree(n, childID)

	if childNode == nil {
		return errors.New("error, child node not found")
	}

	if currentParentNode == nil {
		return errors.New("error, parent node not found")
	}

	// If the current parent is the same as the new parent
	if currentParentNode.GetID() == parentID {
		// Nothing to do
		return nil
	}

	// Move to new parent
	var newParent *Node[T]
	// If new parent is root node
	if n.GetID() == parentID {
		newParent = n
	} else {
		newParent, _ = recurseNodeTree(n, parentID)
		if newParent == nil {
			return errors.New("error, new parent node not found")
		}
	}
	newParent.AddChild(childNode)

	// Remove from old parent
	remainingOldParentChildren := currentParentNode.GetChildren()
	currentParentNode.ClearChildren()
	for _, children := range remainingOldParentChildren {
		// Add all previous children minus the one that was moved away
		if children.GetID() != childID {
			currentParentNode.AddChild(children)
		}
	}

	return nil
}

// Implements the logic to recurse the tree and find a matching children node and parent
// Note: this method cannot be used to search the root node itself
func recurseNodeTree[T any](parent *Node[T], childID string) (*Node[T], *Node[T]) {
	// Loop over the children recursively
	for _, children := range parent.GetChildren() {
		if children.GetID() == childID {
			return children, parent
		}

		resChildren, resParent := recurseNodeTree(children, childID)
		if resChildren != nil && resParent != nil {
			return resChildren, resParent
		}
	}
	return nil, nil
}

// This function prints the tree to stdout
// Note: this function prints the tree starting from the node you call it from
func (n *Node[T]) Print() {
	rootNodeString := fmt.Sprintf("%s\n", n.GetTitle())
	recurseString := recursePrint(n, "", true)
	fmt.Printf("%s%s", rootNodeString, recurseString)
}

// This function returns the tree as a string
// Note: this function prints the tree starting from the node you call it from
func (n *Node[T]) PrintToString() string {
	rootNodeString := fmt.Sprintf("%s\n", n.GetTitle())
	recurseString := recursePrint(n, "", true)
	return fmt.Sprintf("%s%s", rootNodeString, recurseString)
}

// Recurses the tree and prints to string
// Inspired by the output of other Python libraries
func recursePrint[T any](
	parentNode *Node[T],
	previousOutputFormat string,
	isRootNode bool,
) string {
	// Root node needs no space
	spaceRepeat := 3
	if isRootNode {
		spaceRepeat = 0
	}

	// Stores the output of this function
	resultString := ""

	// Loop the children
	for i, children := range parentNode.GetChildren() {
		baseChar := "├"
		// If this is the last node
		if (i + 1) == len(parentNode.GetChildren()) {
			baseChar = "└"
		}

		// Prepare the current output
		currentOutputFormat := fmt.Sprintf("%s%s%s%s", previousOutputFormat, strings.Repeat(" ", spaceRepeat), baseChar, "──")
		output := fmt.Sprintf(
			"%s %s\n",
			currentOutputFormat,
			children.GetTitle(),
		)

		// Store result to string
		resultString = fmt.Sprintf("%s%s", resultString, output)

		// Set the next output format
		nextOutputFormat := previousOutputFormat + strings.Repeat(" ", spaceRepeat) + "│"

		// If we reach the last children of the parent
		if (i + 1) == len(parentNode.GetChildren()) {
			nextOutputFormat = previousOutputFormat + strings.Repeat(" ", spaceRepeat+1)
		}

		// Recurse the children
		recurseString := recursePrint(children, nextOutputFormat, false)

		// Store result to string
		resultString = fmt.Sprintf("%s%s", resultString, recurseString)
	}

	return resultString
}
