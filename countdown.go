package sprint

import (
    "strings"
)
func Countdown(n int) string {
    var countdown strings.Builder

    for i := n; i >= 0; i -= 2 {
        var numStr string
        
        if i == 0 {
            numStr = "0"
        } else {
            temp := i
            for temp > 0 {
                digit := temp % 10
                numStr = string(rune('0' + digit)) + numStr
                temp /= 10
            }
        }

        countdown.WriteString(numStr)
        
        if i > 0 {
            countdown.WriteString(", ")
        } else {
            countdown.WriteString("!")
        }
    }

    return countdown.String()
}