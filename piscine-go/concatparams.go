package piscine

func ConcatParams(args []string) string {
	empStr := ""
	myln := 0
	for i := range args {
		myln = i
	}
	for i := 0; i <= myln; i++ {
		if i != myln {
			empStr = empStr + args[i] + "\n"
		} else {
			empStr = empStr + args[i]
		}
	}
	return empStr
}
