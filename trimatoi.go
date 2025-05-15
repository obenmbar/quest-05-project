package piscine

func TrimAtoi(s string) int {
	sign := 1
	num := 0
	foundDigit := false

	for _, c := range s {
		if c == '-' && !foundDigit {
			sign = -1
		} else if c >= '0' && c <= '9' {
			foundDigit = true
			num = num*10 + int(c-'0')
		}
	}
	return num * sign
}
