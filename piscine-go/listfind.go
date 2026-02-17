package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	for n := l.Head; n != nil; n = n.Next {
		if comp(n.Data, ref) {
			return &n.Data
		}
	}
	return nil
}
