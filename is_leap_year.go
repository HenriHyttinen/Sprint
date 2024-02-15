package sprint

func IsLeapYear(year int) bool {
	// Check if the year is evenly divisible by 4
	if year%4 == 0 {
		// Check if the year is divisible by 100 but not by 400
		if year%100 == 0 {
			if year%400 == 0 {
				return true
			}
			return false
		}
		return true
	}
	return false
}
