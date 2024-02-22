package sprint

import (
	"math"
	"strings"
)

func ConvertAnyToDec(s string, base string) int {
	// Check if the base is valid
	if len(base) < 2 || strings.ContainsAny(base, "+-") || !areCharsUnique(base) {
		return 0
	}

	// Create a map to store the index of each digit in the base
	digitMap := make(map[byte]int)
	for i := 0; i < len(base); i++ {
		digitMap[base[i]] = i
	}

	decimal := 0
	baseLen := len(base)
	for i := 0; i < len(s); i++ {
		// Get the index of the digit in the base
		digitIndex, ok := digitMap[s[i]]
		if !ok {
			return 0 // Invalid digit in string
		}
		// Update the decimal value
		decimal += digitIndex * int(math.Pow(float64(baseLen), float64(len(s)-i-1)))
	}
	return decimal
}

// Helper function to check if characters in a string are unique
func areCharsUnique(s string) bool {
	seen := make(map[rune]bool)
	for _, char := range s {
		if seen[char] {
			return false
		}
		seen[char] = true
	}
	return true
}
