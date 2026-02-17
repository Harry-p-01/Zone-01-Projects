package piscine

func Swap(a *int, b *int) {
	swarp := *a
	*a = *b
	*b = swarp
}
