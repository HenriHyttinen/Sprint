package sprint

func StrSplitBy(s, sep string) []string {
    if s == "" {
        return []string{}
    }

    if sep == "" {
        return []string{s}
    }

    if len(s) == 0 {
        return []string{}
    }

    var result []string
    var start int
    sepLen := len(sep)

    for i := 0; i <= len(s)-sepLen; i++ {
        if s[i:i+sepLen] == sep {
            // Found a separator, add the substring to the result
            result = append(result, s[start:i])
            i += sepLen - 1 // Skip past the separator
            start = i + 1   // Set start of the next substring
        }
    }
    // Add the final substring if there's any
    if start <= len(s) {
        result = append(result, s[start:])
    }
    return result
}