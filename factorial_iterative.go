package sprint

import "math"

func FactorialIterative(n int) int {
    // Handle non-possible values
    if n < 0 {
        return 0
    }

    // Factorial of 0 is 1
    if n == 0 {
        return 1
    }

    result := 1
    for i := 1; i <= n; i++ {
        // Check for overflow
        if math.MaxInt32/result < i {
            return 0
        }
        result *= i
    }
    return result
}