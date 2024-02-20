package sprint

func StrLength(s string) []int {
	runes := 0
	letters := 0
	result := []int{}
	for i := 0; i <= len(s)-1;i++{
		runes++
	}
	letters = len(s)
	result = append(result, runes)
	result = append(result, letters)
	
	return result
}