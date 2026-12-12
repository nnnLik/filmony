package gamification

// Passport decades and milestones mirror const.passport_stamps.
var (
	PassportDecades            = decades1960to2020()
	CountriesTotalMilestones     = []int{5, 10, 20}
	GenresTotalMilestones      = []int{5, 10, 15}
)

func decades1960to2020() []int {
	var out []int
	for d := 1960; d < 2030; d += 10 {
		out = append(out, d)
	}
	return out
}

type stampDefinition struct {
	Title       string
	Description string
}

var passportStampByID = map[string]stampDefinition{
	// Decades use default titles when missing; catalog keys match Python stamp ids.
}

func stampTitle(stampID, fallback string) string {
	if d, ok := passportStampByID[stampID]; ok && d.Title != "" {
		return d.Title
	}
	return fallback
}

func stampDescription(stampID, fallback string) string {
	if d, ok := passportStampByID[stampID]; ok && d.Description != "" {
		return d.Description
	}
	return fallback
}