package sprint

func GetLastRune(s string) rune {
	result := s[len(s)-1]
	return rune(result)
}
