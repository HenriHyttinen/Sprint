package sprint

func AlphaNumber(n int) string {
    var result = ""
    var isnegative bool
    var alphabetlist = "abcdefghijklmnopqrstuvwxyz"

    if n < 0 {
        isnegative = true
        n = n - 2*n
    } else if n == 0 {
        return "a"
    } else {
        isnegative = false
    }

    for n > 0 {
        letterfromalphabets := n % 10
        outputletter := alphabetlist[letterfromalphabets]
        result = string(outputletter) + result
        n = n / 10

    }
    if isnegative {
        return "-" + result
    } else {
        return result
    }
}