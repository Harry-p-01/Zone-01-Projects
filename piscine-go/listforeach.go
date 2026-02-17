package piscine

func ListForEach(l *List, f func(*NodeL)) {
	for it := l.Head; it != nil; it = it.Next {
		f(it)
	}
}

func Add2_node(node *NodeL) {
	if v, ok := node.Data.(int); ok {
		node.Data = v + 2
	} else if v, ok := node.Data.(string); ok {
		node.Data = v + "2"
	}
}

func Subtract3_node(node *NodeL) {
	Add2_node(node)
	if v, ok := node.Data.(int); ok {
		node.Data = v - 5
	} else if v, ok := node.Data.(string); ok {
		node.Data = v[:len(v)-1] + "-3"
	}
}
