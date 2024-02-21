package sprint

func StrConcatWith(strs []string, sep string) string {
    result := ""
    for i, string := range strs {
        if i < len(strs)-1 {
            result += string
            result += sep
        } else {
            result += string
        }
    }
    return result
}