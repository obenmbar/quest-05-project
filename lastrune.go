package piscine

func LastRune(s string) rune {
	ls := []rune(s)
	return ls[len([]rune(s))-1]
}
