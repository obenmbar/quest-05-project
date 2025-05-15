package piscine

func Compare(a, b string) int {
	ab := 0
	if a == b {
		ab = 0
	} else if a > b {
		ab = 1
	} else if a < b {
		ab = -1
	}

	return ab
}
