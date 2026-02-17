package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}
	mid := getMiddle(l)
	second := mid.Next
	mid.Next = nil
	return mergeSorted(ListSort(l), ListSort(second))
}

func getMiddle(l *NodeI) *NodeI {
	slow, fast := l, l
	for fast.Next != nil && fast.Next.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
	}
	return slow
}

func mergeSorted(l1, l2 *NodeI) *NodeI {
	dummy := &NodeI{}
	curr := dummy
	for l1 != nil && l2 != nil {
		if l1.Data < l2.Data {
			curr.Next, l1 = l1, l1.Next
		} else {
			curr.Next, l2 = l2, l2.Next
		}
		curr = curr.Next
	}
	if l1 != nil {
		curr.Next = l1
	} else {
		curr.Next = l2
	}
	return dummy.Next
}
