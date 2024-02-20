package sprint

func SortIntegerTable(table []int) []int {
    lengthoftable := len(table)
    for times := 0; times < lengthoftable; times++ {


        for i := 0; i <= lengthoftable-2; i++ {
            if table[i] > table[i+1] {
                table[i], table[i+1] = table[i+1], table[i]
            }
        }
    }
    return table
}