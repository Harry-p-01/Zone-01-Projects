package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	tNode := node
	if node.Parent == nil {
		root = rplc
	} else if node == node.Parent.Left {
		tNode.Parent.Left = rplc
	} else if node == node.Parent.Right {
		tNode.Parent.Right = rplc
	}
	if rplc != nil {
		rplc.Parent = node.Parent
	}
	return root
}
