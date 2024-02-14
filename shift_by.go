package sprint

func ShiftBy(r rune, step int) rune {
	rtoint := int(r)
	result := rtoint + step
	for result > 122 {
		result = result - 26
	}
	return rune(result)
}