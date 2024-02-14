package sprint

import (
	"fmt"
	"strings"
)

func Season(month string) string {
	month = strings.ToLower(month)
	switch month {
	case "jan", "feb", "dec":
		return "winter"
	case "mar", "apr", "may":
		return "spring"
	case "jun", "jul", "aug":
		return "summer"
	case "sep", "oct", "nov":
		return "autumn"
	default:
		return fmt.Sprint("invalid input: %s", month)
	}
}
