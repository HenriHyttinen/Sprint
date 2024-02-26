package sprint

func Sqrt(n int) int {
	if n == 0 || n == 1 {
		return n
	}
	start, end := 1, n
	res := 0
	for start <= end {
		mid := (start + end) / 2
		if mid*mid == n {
			return mid
		}
		if mid*mid < n {
			start = mid + 1
			res = mid
		} else {
			end = mid - 1
		}
	}
	if res*res == n {
		return res
	} else {
		return 0
	}
}
