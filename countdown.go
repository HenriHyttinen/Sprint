package sprint

import (
    
)
func Countdown(n int) string {
    var countdown string

    // Start the countdown from n
    for i := n; i >= 0; i -= 2 {
        // Convert the current number to a string
        var numStr string
        
        // Handle the case when the number is 0 separately
        if i == 0 {
            numStr = "0"
        } else {
            // Loop to extract digits and append to numStr
            temp := i
            for temp > 0 {
                digit := temp % 10
                // Convert digit to its ASCII character representation
                numStr = string(rune('0' + digit)) + numStr
                temp /= 10
            }
        }

        // Write the number to the countdown string
        countdown += numStr
        
        // Add comma and space if the number is not the last one
        if i > 0 {
            countdown += ", "
        } else {
            // Add exclamation mark if the number is the last one
            countdown += "!"
        }
    }

    return countdown
}