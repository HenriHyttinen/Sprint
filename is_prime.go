package sprint

import "math"

func IsPrime(n int) bool {
    if n <= 1 {
        return false
    }
    if n == 2 || n == 3 {
        return true
    }

    sqrt := int(math.Sqrt(float64(n))) + 1
    for i := 2; i < sqrt; i++ {
        if n%i == 0 {
            return false
        }
    }
    return true
}