package sprint

func ReverseAlphabet(step int) string {
    if step <= 0 {
        step = 1
    }

    alphabet := "abcdefghijklmnopqrstuvwxyz"
    var result string

    // Start from the end of the alphabet and move backwards
    for i := len(alphabet) - 1; i >= 0; i -= step {
        result += string(alphabet[i])
    }

    return result
}
