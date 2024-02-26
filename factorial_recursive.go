package sprint

func FactorialRecursive(n int) int {
    if n < 0 {
        return 0
    }

    if n == 0 {
        return 1
    }

    return factorialHelper(n, 1)
}

func factorialHelper(n, result int) int {
    if n == 0 {
        return result
    }

    return factorialHelper(n-1, result*n)
}