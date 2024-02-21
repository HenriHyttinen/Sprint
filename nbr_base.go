package sprint


func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		count := 0
		for _, char2 := range base {
			if char == char2 {
				count++
			}
		}
		if count > 1 {
			return false
		}
	}
	return true
}

func NbrBase(n int, base string) string {
	if !isValidBase(base) {
		return "NV"
	}

	isNegative := false
	if n < 0 {
		isNegative = true
		n = -n
	}

	baseMap := make(map[int]rune)
	for i, char := range base {
		baseMap[i] = char
	}

	result := ""
	if n == 0 {
		return "0"
	}

	for n > 0 {
		remainder := n % len(base)
		result = string(baseMap[remainder]) + result
		n = n / len(base)
	}

	if isNegative {
		result = "-" + result
	}

	return result
}