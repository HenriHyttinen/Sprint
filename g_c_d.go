package sprint

func CalculateGCD(a, b int) int {
    min := a
    if b < a {
        min = b
    }

    gcd := 1

    for i := 1; i <= min; i++ {
        if a%i == 0 && b%i == 0 {
            gcd = i
        }
    }

    return gcd


}