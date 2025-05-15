package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var s []int
	if n == 0 {
		z01.PrintRune('0')
	} else if n > 0 {
		for i := 0; n != 0; i++ {
			s = append(s, n%10)
			n /= 10
		}
		for i := 0; i < len(s); i++ {
			for j := i + 1; j < len(s); j++ {
				if s[j] < s[i] {
					s[i], s[j] = s[j], s[i]
				}
			}
		}
		for i := 0; i < len(s); i++ {
			z01.PrintRune(rune(s[i] + '0'))
		}
	}
}
