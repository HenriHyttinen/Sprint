package sprint

func StrCompare(a, b string) int {
    minlength := 0
    i := 0
    if a == b {
        return 0
    }

    if len(a) > len(b) {
        minlength = len(b)
    }

    if len(a) < len(b) {
        minlength = len(a)
    }

    if len(a) == len(b) {
        minlength = len(a)
    }

    for i < minlength {
        if a[i] != b[i] {
            break
        }
        i++
    }

    if i == minlength {
        if len(a) > len(b) {
            return 1
        } else if len(a) < len(b) {
            return -1
        } else {
            return 0
        }
    } else {
        if a[i] > b[i] {
            return 1
        } else {
            return -1
        }
    }
    return 0
}

func IsSorted(f func(a, b string) int, arr []string) bool {
    var sortedasc bool
    var sorteddesc bool

    for i := 0; i < len(arr)-1; i++ {
        if f(arr[i], arr[i+1]) == -1 {
            sortedasc = true
            if sortedasc == true && sorteddesc == true {
                return false
            }
        } else if f(arr[i], arr[i+1]) == 1 {
            sorteddesc = true
            if sortedasc == true && sorteddesc == true {
                return false
            }
        } else {
            continue
        }
    }
    return true

}