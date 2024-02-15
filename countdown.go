package sprint

func Countdown(n int) string {
	var countdown string

	for i := n; i >= 0; i -= 2 {
		var numStr string

		if i == 0 {
			numStr = "0"
		} else {
			temp := i
			for temp > 0 {
				digit := temp % 10
				numStr = string(rune('0'+digit)) + numStr
				temp /= 10
			}
		}

		countdown += numStr

		if i > 1 {
			countdown += ", "
		} else if i == 1 && n%2 == 0 {
			countdown += " "
		} else if i == 1 && n%2 != 0 {
			countdown += ""
		} else {
			countdown += "!"
		}
	}

	return countdown
}
