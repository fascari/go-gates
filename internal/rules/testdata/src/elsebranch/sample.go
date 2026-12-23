package sample

func fee(days int) int {
	total := 0
	if days > 30 {
		total = 10
	} else { // want "else branch"
		total = 1
	}
	return total
}

func label(days int) string {
	if days > 30 {
		return "late"
	} else if days > 0 { // want "else branch"
		return "due"
	}
	return "new"
}
