package repository

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// parseRelativeAge parses simple PHP strtotime-like relative date
// expressions such as "-1 week", "-2 days", "+3 hours" into an absolute
// time.Time computed from time.Now(). Only a single "<sign><number> <unit>"
// term is supported, which covers every value used by this service
// (LIMIT_MESSAGES_AGE).
func parseRelativeAge(expr string) (time.Time, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) != 2 {
		return time.Time{}, fmt.Errorf("unsupported relative age expression: %q", expr)
	}

	amount, err := strconv.Atoi(fields[0])
	if err != nil {
		return time.Time{}, fmt.Errorf("unsupported relative age expression: %q", expr)
	}

	unit := strings.ToLower(strings.TrimSuffix(fields[1], "s"))
	now := time.Now()

	switch unit {
	case "second":
		return now.Add(time.Duration(amount) * time.Second), nil
	case "minute":
		return now.Add(time.Duration(amount) * time.Minute), nil
	case "hour":
		return now.Add(time.Duration(amount) * time.Hour), nil
	case "day":
		return now.AddDate(0, 0, amount), nil
	case "week":
		return now.AddDate(0, 0, amount*7), nil
	case "month":
		return now.AddDate(0, amount, 0), nil
	case "year":
		return now.AddDate(amount, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported relative age unit: %q", fields[1])
	}
}
