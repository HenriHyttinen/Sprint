package sprint

func ReverseAlphabetValue(ch rune) rune {
	ch_to_int := int(ch)
	delta_from_a := ch_to_int - 97
	delta_from_z := 122 - ch_to_int
	return rune(ch_to_int - delta_from_a + delta_from_z)
}
