package sprint

func SubstrIndex(s string, toFind string) int {

    if s == "" && toFind == "" {
        return 0
    }

    if toFind == "" {
        return 0
    }

    lentofind := len(toFind)

    if len(toFind) > len(s) {
        return -1
    }

    for i, _ := range s {
        if i+lentofind <= len(s) {
            if s[i:i+lentofind] == toFind {
                return i
            }
        }

    }
    return -1
}