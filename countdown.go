package sprint

import (
    "fmt"
    "strings"
)

func Countdown(n int) string {
    var countdown strings.Builder

    
    for i := n; i >= 0; i -= 2 {
        countdown.WriteString(fmt.Sprintf("%d", i))
        if i > 0 {
            countdown.WriteString(", ")
        } else {
            countdown.WriteString("!")
        }
    }

    return countdown.String()
}
