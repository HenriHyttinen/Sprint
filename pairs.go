package sprint

import "fmt"

func Pairs() string {
	var pairs string

	for tens1 := 0; tens1 <= 9; tens1++ {
		for ones1 := 0; ones1 <= 9; ones1++ {
			for tens2 := tens1; tens2 <= 9; tens2++ {
				start := 0
				if tens1 == tens2 {
					start = ones1 + 1
				}
				for ones2 := start; ones2 <= 9; ones2++ {
					pairs += fmt.Sprintf("%02d %02d, ", tens1*10+ones1, tens2*10+ones2)
				}
			}
		}
	}

	if len(pairs) > 2 {
		pairs = pairs[:len(pairs)-2]
	}

	return pairs
}

