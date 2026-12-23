package x

func GetDays() int {
	return 4
}

func Fee(isLate bool) int {
	if isLate {
		return 2
	} else {
		return 1
	}
}
