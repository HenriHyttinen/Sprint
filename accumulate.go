package sprint

func Accumulate(n int) int {
	if n < 0 {
		return 0
	}

	sum := 0
	for i := 0; i <= n; i++ {
		sum += i
	}
	return sum
}

func main() {
	// Test cases
	println(Accumulate(4))  // Output: 10
	println(Accumulate(0))  // Output: 0
	println(Accumulate(-4)) // Output: 0
}
