package sprint

func ArrAny(f func(string) bool, a []string) bool {
	for _, str := range a {
		if f(str) {
			return true
		}
	}
	return false
}

func IsLower(s string) bool {
	for _, char := range s {
		if !('a' <= byte(char) && byte(char) <= 'z') {
			return false
		}
	}
	return true
}

func IsNumeric(s string) bool {
	for _, char := range s {
		if !('0' <= byte(char) && byte(char) <= '9') {
			return false
		}
	}
	return true
}

func IsUpper(s string) bool {
	for _, char := range s {
		if !('A' <= byte(char) && byte(char) <= 'Z') {
			return false
		}
	}
	return true
}

func IsAlphanumeric(s string) bool {
	for _, char := range s {
		if !(isLower(byte(char)) || isUpper(byte(char)) || isNumeric(byte(char))) {
			return false
		}
	}
	return true
}

func isLower(char byte) bool {
	return 'a' <= char && char <= 'z'
}

func isNumeric(char byte) bool {
	return '0' <= char && char <= '9'
}

func isUpper(char byte) bool {
	return 'A' <= char && char <= 'Z'
}

func isAlphanumeric(char byte) bool {
	return isLower(char) || isUpper(char) || isNumeric(char)
}
