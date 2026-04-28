package validator

import (
	"fmt"
	"regexp"
)

func ValidateDate(date string) bool {
	fmt.Println(date)
	if date == "" {
		return false
	}
	matched, _ := regexp.MatchString(`^(0[1-9]|1[0-2])-\d{4}$`, date)
	return matched
}
