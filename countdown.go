package sprint

func Countdown(n int) string {
	var result string
	for x := n; x >= 0; x -= 2 {
		result += intToASCII(x)

		if x > 0 {
			result += ", "
		}
	}

	if n % 2 != 0{
	result += "0!"
	} else {
	result += "!"
	}

	return result

}

func intToASCII(n int) string {
	digits := "0123456789"
	var result string
	if n == 0 {
		return "0"
	}

	for n > 0 {
		digit := n % 10
		n /= 10
		result = string(digits[digit]) + result
	}
	return result
}