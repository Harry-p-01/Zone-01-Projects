package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	node := &NodeI{Data: data_ref}
	if l == nil || l.Data > data_ref {
		node.Next = l
		return node
	}
	curr := l
	for curr.Next != nil && curr.Next.Data < data_ref {
		curr = curr.Next
	}
	node.Next = curr.Next
	curr.Next = node
	return l
}
