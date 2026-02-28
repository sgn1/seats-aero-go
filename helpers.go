package seatsaero

import "strconv"

func itoa(v int) string { return strconv.Itoa(v) }
func btoa(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
