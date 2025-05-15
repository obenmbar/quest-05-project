package piscine

func ToLower(s string) string {
	kk := ""
	for _, i := range s {
		if i >= 'A' && i <= 'Z' {
			kk += string(i + 32)
		} else {
			kk += string(i)
		}
	}
	return kk
}
