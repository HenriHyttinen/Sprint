package sprint

func BalancedParentheses(input string) bool {
    var stack []rune

    for _, char := range input {
        switch char {
        case '(', '{', '[':
            stack = append(stack, char)
        case ')', '}', ']':
            if len(stack) == 0 {
                return false
            }
            last := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            if (char == ')' && last != '(') || (char == '}' && last != '{') || (char == ']' && last != '[') {
                return false
            }
        }
    }

    return len(stack) == 0
}