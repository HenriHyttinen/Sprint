package sprint

import "math"

func FactorialRecursive(n int) int {
    if n < 0 {
        return 0
    }

    if n == 0 {
        return 1
    }

    return factorialHelper(n)
}

func factorialHelper(n int) int {

    if n == 0 {
        return 1
    }

    if math.MaxInt32/n < FactorialRecursive(n-1) {
        return 0
    }

    return n * FactorialRecursive(n-1)
}