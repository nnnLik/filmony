package achievements

// RarityTierForPercent mirrors const.achievements.rarity_tier_for_percent.
func RarityTierForPercent(rarityPercent *float64) *string {
	if rarityPercent == nil {
		return nil
	}
	p := *rarityPercent
	var tier string
	switch {
	case p >= 20.0:
		tier = "common"
	case p >= 5.0:
		tier = "uncommon"
	case p >= 1.0:
		tier = "rare"
	case p >= 0.1:
		tier = "epic"
	default:
		tier = "legendary"
	}
	return &tier
}

func progressPercent(current, target *int) *float64 {
	if current == nil || target == nil || *target <= 0 {
		return nil
	}
	p := float64(*current) / float64(*target)
	if p > 1 {
		p = 1
	}
	v := float64(int(p*10000+0.5)) / 100
	return &v
}
