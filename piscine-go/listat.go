package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	for ; l != nil && pos > 0; pos-- {
		l = l.Next
	}
	return l
}
