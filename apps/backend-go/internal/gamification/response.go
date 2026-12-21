package gamification

// GamificationResponse matches api.gamification.schemas.GamificationResponse.
type GamificationResponse struct {
	Passport     PassportResult `json:"passport"`
	Marathons    []any          `json:"marathons"`
	ShelfPhysics ShelfPhysics   `json:"shelf_physics"`
}

// PublicPassportResponse matches PublicPassportResponse schema.
type PublicPassportResponse struct {
	Stamps        []Stamp `json:"stamps"`
	UnlockedCount int     `json:"unlocked_count"`
}
