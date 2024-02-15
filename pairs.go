package sprint

import "fmt"

func Pairs() string {
	var pairs string
	for i := 0; i <= 9; i++ {

		for j := i; j <= 9; j++ {

			for k := i; k <= 9; k++ {
				var start int
				if k == i {
					start = j + 1
				} else {
					start = 0
				}
				for l := start; l <= 9; l++ {
					pairs += fmt.Sprintf("%02d %02d, ", i*10+j, k*10+l)
				}
			}
		}
	}
	pairs = pairs[:len(pairs)-2]

	return pairs
}

