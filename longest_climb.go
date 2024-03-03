package sprint

func LongestClimb(arr []int) []int {
    if len(arr) == 0 {
        return nil
    }

    maxStart, maxLen, currStart, currLen := 0, 1, 0, 1

    for i := 1; i < len(arr); i++ {
        if arr[i] > arr[i-1] {
            currLen++
            if currLen > maxLen {
                maxLen = currLen
                maxStart = currStart
            }
        } else {
            currLen = 1
            currStart = i
        }
    }

    return arr[maxStart : maxStart+maxLen]
}