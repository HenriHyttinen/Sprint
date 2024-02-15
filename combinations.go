package sprint

import "fmt"

func Combinations() string {
    var triplets string

    // Loop through hundreds place
    for i := 0; i <= 7; i++ {
        // Loop through tens place
        for j := i + 1; j <= 8; j++ {
            // Loop through ones place
            for k := j + 1; k <= 9; k++ {
                triplets += fmt.Sprintf("%d%d%d, ", i, j, k)
            }
        }
    }

    // Remove the trailing comma and space
    if len(triplets) > 2 {
        triplets = triplets[:len(triplets)-2]
    }

    return triplets
}
