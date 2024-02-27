package sprint

func IsNegative(n int) bool {
	return n < 0
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	maxDivisor := intSqrt(n)
	for d := 3; d <= maxDivisor; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func intSqrt(n int) int {
	x := n
	y := (x + 1) / 2
	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}

func ArrMap(f func(int) bool, a []int) []bool {
	result := make([]bool, len(a))
	for i, v := range a {
		result[i] = f(v)
	}
	return result
}
