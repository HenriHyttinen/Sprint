package sprint

func IntVsFloat(i int, f float32) string {
	itf := float32(i)
	if itf == f {
		return "Integer"
	} else if > itf {
		return "Float"
	} else {
		return "Same"
	}
}