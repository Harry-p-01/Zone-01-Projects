package piscine

func BTreeLevelCount(root *TreeNode) int {
	if root == nil {
		return 0
	}
	toRight := BTreeLevelCount(root.Right)
	toLeft := BTreeLevelCount(root.Left)
	if toLeft > toRight {
		return toLeft + 1
	}
	return toRight + 1
}
