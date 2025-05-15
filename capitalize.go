package piscine

func Capitalize(s string) string {
	ss := []rune(s)
	new := true
	for j, i := range ss {
		if i >= 'A' && i <= 'Z' {
			ss[j] = i + ('a' - 'A')
		}
		for j, i := range ss {
			if i >= 'a' && i <= 'z' && new {
				new = false
				ss[j] = i - 32
			} else if i >= '0' && i <= 'z' {
				new = false
			} else {
				new = true
			}
		}
	}
	return string(ss)
}
