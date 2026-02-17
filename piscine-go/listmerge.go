package piscine

func ListMerge(l1 *List, l2 *List) {
	if l1 == nil || l2 == nil || l2.Head == nil {
		return
	}
	curr := l2.Head
	for curr != nil {
		ListPushBack(l1, curr.Data)
		curr = curr.Next
	}
}
