package loan

const maxdays = 30

func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "Cannot be negative"
	}
	if days == 0 {
		return false, "Cannot be 0"
	}
	if days > maxdays {
		return false, "Period longer 30"

	}
	return true, "True"

}
