package sprint

func BetweenLimits(from, to rune) string {

	if from > to {
		from, to = to, from
	}

	var result []rune

	for r := from + 1; r < to; r++ {
		result = append(result, r)
	}

	return string(result)
}
