package piscine

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	res := strs[0]
	for _, i := range strs[1:] {
		res = res + sep + i
	}
	return res
}
