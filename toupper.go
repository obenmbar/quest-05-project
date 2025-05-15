package piscine

func ToUpper(s string) string {
	ss := ""
	for _, i := range s {
		if i >= 'a' && i <= 'z' {
			ss = ss + string(i- ('a'-'A'))
		} else {
			ss = ss + string(i)
		}
	}
	return ss
}
