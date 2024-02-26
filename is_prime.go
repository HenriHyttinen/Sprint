package sprint

func IsPrime(n int) bool {
    if n <= 1 {
        return false
    }
    if n == 2 || n == 3 {
        return true
    }

    sqrt := intSqrt(n) + 1
    for i := 2; i < sqrt; i++ {
        if n%i == 0 {
            return false
        }
    }
    return true
}

func intSqrt(n int) int {
    x := n
    y := 1
    for x > y {
        x = (x + y) / 2
        y = n / x
    }
    return x
}