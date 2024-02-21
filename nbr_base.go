package sprint

import
	"strings"

func NbrBase(n int, base string) string {
	if len(base) < 2 || strings.ContainsAny(base, "+-") {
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