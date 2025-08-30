package node_test

import (
	"testing"

	"github.com/lcucurachi/go-tree/node"
)

type printToStringTestInputs struct {
	nodes         []*node.Node[string]
	relationships map[string]string
}

type printToStringTestCase struct {
	testTitle   string
	inputData   printToStringTestInputs
	expectation string
}

func Test_Print(t *testing.T) {

	testCases := []printToStringTestCase{
		{
			testTitle: "Simple tree with some children",
			inputData: printToStringTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
			},
			expectation: "root\n" +
				"├── children_1\n" +
				"├── children_2\n" +
				"│   └── children_2_1\n" +
				"│       ├── children_2_2_1\n" +
				"│       └── children_2_2_2\n" +
				"└── children_3\n",
		},
	}

	for _, testCase := range testCases {
		printToString_tester_func(t, testCase)
	}
}

func printToString_tester_func(t *testing.T, testCase printToStringTestCase) {
	rootNode := node.NewNode[string]("root", "root")

	t.Log("Test Title: " + testCase.testTitle)

	// Build the tree
	for _, iterNode := range testCase.inputData.nodes {
		err := rootNode.AddChild(iterNode)
		Equal(t, err, nil)
	}
	for children, parent := range testCase.inputData.relationships {
		err := rootNode.MoveNodeParent(children, parent)
		Equal(t, err, nil)
	}

	// Test the result
	result := rootNode.PrintToString()
	Equal(t, result, testCase.expectation)
}

type moveNodeParentTestInputs struct {
	nodes            []*node.Node[string]
	relationships    map[string]string
	newRelationships map[string]string
}

type moveNodeParentTestCase struct {
	testTitle   string
	inputData   moveNodeParentTestInputs
	expectation string
}

func Test_MoveNodeParent(t *testing.T) {

	testCases := []moveNodeParentTestCase{
		{
			testTitle: "Move a children of children to root node",
			inputData: moveNodeParentTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
				newRelationships: map[string]string{
					"children_2_2_2": "root",
				},
			},
			expectation: "root\n" +
				"├── children_1\n" +
				"├── children_2\n" +
				"│   └── children_2_1\n" +
				"│       └── children_2_2_1\n" +
				"├── children_3\n" +
				"└── children_2_2_2\n",
		},
		{
			testTitle: "Move a children of root node to root node",
			inputData: moveNodeParentTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1": "children_2",
				},
				newRelationships: map[string]string{
					"children_3": "root",
				},
			},
			expectation: "root\n" +
				"├── children_1\n" +
				"├── children_2\n" +
				"│   └── children_2_1\n" +
				"└── children_3\n",
		},
		{
			testTitle: "Move a children to another non-root parent node",
			inputData: moveNodeParentTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_3", "children_3"),
					node.NewNode[string]("children_4", "children_4"),
				},
				relationships: map[string]string{
					"children_2_1": "children_2",
				},
				newRelationships: map[string]string{
					"children_4": "children_3",
				},
			},
			expectation: "root\n" +
				"├── children_1\n" +
				"├── children_2\n" +
				"│   └── children_2_1\n" +
				"└── children_3\n" +
				"    └── children_4\n",
		},
		{
			testTitle: "Move a children to the same parent node",
			inputData: moveNodeParentTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_3", "children_3"),
					node.NewNode[string]("children_4", "children_4"),
				},
				relationships: map[string]string{
					"children_2_1": "children_2",
				},
				newRelationships: map[string]string{
					"children_2_1": "children_2",
				},
			},
			expectation: "root\n" +
				"├── children_1\n" +
				"├── children_2\n" +
				"│   └── children_2_1\n" +
				"├── children_3\n" +
				"└── children_4\n",
		},
	}

	for _, testCase := range testCases {
		moveNodeParent_tester_func(t, testCase)
	}
}

func moveNodeParent_tester_func(t *testing.T, testCase moveNodeParentTestCase) {
	rootNode := node.NewNode[string]("root", "root")

	t.Log("Test Title: " + testCase.testTitle)

	// Build the tree
	for _, iterNode := range testCase.inputData.nodes {
		err := rootNode.AddChild(iterNode)
		Equal(t, err, nil)
	}
	for children, parent := range testCase.inputData.relationships {
		err := rootNode.MoveNodeParent(children, parent)
		Equal(t, err, nil)
	}

	// Move the nodes for the test case
	for children, parent := range testCase.inputData.newRelationships {
		err := rootNode.MoveNodeParent(children, parent)
		Equal(t, err, nil)
	}

	// Test the result
	result := rootNode.PrintToString()
	Equal(t, result, testCase.expectation)
}

type findNodeTestInputs struct {
	nodes         []*node.Node[string]
	relationships map[string]string
	findNodeID    string
}

type findNodeTestCase struct {
	testTitle     string
	inputData     findNodeTestInputs
	titleExpected string
	resultIsNil   bool
}

func Test_FindNode(t *testing.T) {

	testCases := []findNodeTestCase{
		{
			testTitle: "Find a children of level 2",
			inputData: findNodeTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
				findNodeID: "children_2_1",
			},
			titleExpected: "children_2_1",
			resultIsNil:   false,
		},
		{
			testTitle: "Find a children of level 3",
			inputData: findNodeTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
				findNodeID: "children_2_2_2",
			},
			titleExpected: "children_2_2_2",
			resultIsNil:   false,
		},
		{
			testTitle: "Find a children of root",
			inputData: findNodeTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
				findNodeID: "children_3",
			},
			titleExpected: "children_3",
			resultIsNil:   false,
		},
		{
			testTitle: "Find root node",
			inputData: findNodeTestInputs{
				nodes: []*node.Node[string]{
					node.NewNode[string]("children_1", "children_1"),
					node.NewNode[string]("children_2", "children_2"),
					node.NewNode[string]("children_2_1", "children_2_1"),
					node.NewNode[string]("children_2_2_1", "children_2_2_1"),
					node.NewNode[string]("children_2_2_2", "children_2_2_2"),
					node.NewNode[string]("children_3", "children_3"),
				},
				relationships: map[string]string{
					"children_2_1":   "children_2",
					"children_2_2_1": "children_2_1",
					"children_2_2_2": "children_2_1",
				},
				findNodeID: "root",
			},
			titleExpected: "",
			resultIsNil:   true,
		},
	}

	for _, testCase := range testCases {
		findNode_tester_func(t, testCase)
	}
}

func findNode_tester_func(t *testing.T, testCase findNodeTestCase) {
	rootNode := node.NewNode[string]("root", "root")

	t.Log("Test Title: " + testCase.testTitle)

	// Build the tree
	for _, iterNode := range testCase.inputData.nodes {
		err := rootNode.AddChild(iterNode)
		Equal(t, err, nil)
	}
	for children, parent := range testCase.inputData.relationships {
		err := rootNode.MoveNodeParent(children, parent)
		Equal(t, err, nil)
	}

	// Test the result
	resultNode := rootNode.FindNode(testCase.inputData.findNodeID)
	if testCase.resultIsNil {
		Equal(t, resultNode, nil)
	} else {
		Equal(t, resultNode.GetID(), testCase.titleExpected)
	}
}

func Test_Basic_Operations(t *testing.T) {
	id := "aabbcc"
	title := "children_1"
	expectedData := "test data"
	nodeWithData := node.NewNode[string](id, title)
	nodeWithData.SetData(&expectedData)

	rootNode := node.NewNode[string]("root", "root")

	t.Log("Test Title: Test_Basic_Operations")

	// Build the tree
	err := rootNode.AddChild(nodeWithData)
	Equal(t, err, nil)

	// Test GetChildren
	children := rootNode.GetChildren()
	Equal(t, len(children), 1)

	testNode := children[0]
	NotEqual(t, testNode, nil)

	// Test GetTitle
	Equal(t, testNode.GetTitle(), title)

	// Test GetID
	Equal(t, testNode.GetID(), id)

	// Test GetData
	NotEqual(t, testNode.GetData(), nil)
	Equal(t, *testNode.GetData(), expectedData)

	// Test Clear Children
	rootNode.ClearChildren()
	Equal(t, len(rootNode.GetChildren()), 0)

}

func Equal[V comparable](t *testing.T, got, expected V) {
	t.Helper()

	if expected != got {
		t.Errorf("assert.Equal(t, \ngot: %v, \nexpected: %v\n)", got, expected)
	}
}

func NotEqual[V comparable](t *testing.T, got, expected V) {
	t.Helper()

	if expected == got {
		t.Errorf("assert.Equal(t, \ngot: %v, \nexpected: %v\n)", got, expected)
	}
}
