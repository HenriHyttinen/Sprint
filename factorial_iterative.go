package sprint

import "math"

func FactorialIterative(n int) int {
    if n < 0 {
        return 0
    }

    if n == 0 {
        return 1
    }

    result := 1
    for i := 1; i <= n; i++ {
        if math.MaxInt32/result < i {
            return 0
        }
        result *= i
    }
    return result
}