package piscine

func Index(s string, toFind string) int {
	lens := len(s)
	lento := len(toFind)
	if lento > lens {
		return -1
	}
	for i := 0; i < lens-lento; i++ {
		if s[i:i+lento] == toFind {
			return i
		}
	}
	return -1
}
