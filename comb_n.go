package sprint

import "fmt"

func CombN(n int) []string {
    var result []string
    var comb func(prefix string, start int)
    comb = func(prefix string, start int) {
        if len(prefix) == n {
            result = append(result, prefix)
            return
        }
        for i := start; i < 10; i++ {
            comb(prefix+fmt.Sprint(i), i+1)
        }
    }
    comb("", 0)
    return result
}
