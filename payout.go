package sprint

func Payout(amount int, denominations []int) (payout []int) {
    for i := 0; i < len(denominations); i++ {
        for j := i + 1; j < len(denominations); j++ {
            if denominations[i] < denominations[j] {
                denominations[i], denominations[j] = denominations[j], denominations[i]
            }
        }
    }

    for _, d := range denominations {
        for amount >= d {
            payout = append(payout, d)
            amount -= d
        }
    }
    if amount > 0 {
        return []int{} 
    }
    return payout
}