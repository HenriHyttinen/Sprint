package sprint

import (
    "sort"
    "strings"
)

func AreAnagrams(str1, str2 string) bool {
    str1 = strings.ReplaceAll(str1, " ", "")
    str2 = strings.ReplaceAll(str2, " ", "")
    str1 = strings.ToLower(str1)
    str2 = strings.ToLower(str2)

    chars1 := strings.Split(str1, "")
    chars2 := strings.Split(str2, "")

    sort.Strings(chars1)
    sort.Strings(chars2)

    return strings.Join(chars1, "") == strings.Join(chars2, "")
}