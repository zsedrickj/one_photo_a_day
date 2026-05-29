package services

import "time"

const DefaultTimezone = "Asia/Manila"

func NormalizeTimezone(timezone string) string {
	if timezone == "" {
		return DefaultTimezone
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return DefaultTimezone
	}
	return timezone
}

func LocationForTimezone(timezone string) *time.Location {
	loc, err := time.LoadLocation(NormalizeTimezone(timezone))
	if err != nil {
		return time.FixedZone("PHT", 8*60*60)
	}
	return loc
}
