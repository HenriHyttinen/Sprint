package sprint

func SplitWhitespaces(s string) []string {
    result := []string{}
    word := []rune{}

    for _, letter := range s {

        if letter == ' ' || letter == '\t' || letter == '\n' {
            result = append(result, string(word))
            word = []rune{}
        } else {
            word = append(word, letter)
        }

    }
    result = append(result, string(word))
    return result
}