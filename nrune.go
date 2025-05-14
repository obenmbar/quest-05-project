package piscine

func NRune(s string, n int) rune {
	if n <= len([]rune(s)) && n >= 0 {
		nr := []rune(s)
		return nr[n-1]
	} else {
		return 0
	}
}
