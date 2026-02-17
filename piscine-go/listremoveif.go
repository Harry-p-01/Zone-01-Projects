package piscine

// type NodeL struct {
// 	Data interface{}
// 	Next *NodeL
// }

// type List struct {
// 	Head *NodeL
// 	Tail *NodeL
// }
func ListRemoveIf(l *List, data_ref interface{}) {
	if l == nil {
		return
	}
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}
	c := l.Head
	for c != nil && c.Next != nil {
		if c.Next.Data == data_ref {
			c.Next = c.Next.Next
		} else {
			c = c.Next
		}
	}
}
