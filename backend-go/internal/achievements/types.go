package achievements

import (
	"encoding/json"
	"time"
)

// ItemResponse matches api.achievements.schemas.AchievementItemResponse.
type ItemResponse struct {
	Slug                 string          `json:"slug"`
	Kind                 string          `json:"kind"`
	FamilySlug           *string         `json:"family_slug"`
	Tier                 *int            `json:"tier"`
	Title                string          `json:"title"`
	Description          *string         `json:"description"`
	IconKey              *string         `json:"icon_key"`
	CollectionSlug       *string         `json:"collection_slug"`
	TargetValue          *int            `json:"target_value"`
	ProgressCurrent      *int            `json:"progress_current"`
	ProgressTarget       *int            `json:"progress_target"`
	ProgressPercent      *float64        `json:"progress_percent"`
	Unlocked             bool            `json:"unlocked"`
	UnlockedAt           *time.Time      `json:"unlocked_at"`
	UnlockContext        json.RawMessage `json:"unlock_context"`
	HoldersCount         int             `json:"holders_count"`
	EligibleUsersCount   int             `json:"eligible_users_count"`
	RarityPercent        *float64        `json:"rarity_percent"`
	RarityTier           *string         `json:"rarity_tier"`
	RarityCalculatedAt   *time.Time      `json:"rarity_calculated_at"`
	IsPinned             bool            `json:"is_pinned"`
	PinSlotIndex         *int            `json:"pin_slot_index"`
	SortOrder            int             `json:"sort_order"`
}

// ListResponse matches MyAchievementsListResponse.
type ListResponse struct {
	Items []ItemResponse `json:"items"`
}

// ComparedItem matches ComparedAchievementResponse.
type ComparedItem struct {
	Slug               string          `json:"slug"`
	Kind               string          `json:"kind"`
	Title              string          `json:"title"`
	Description        *string         `json:"description"`
	IconKey            *string         `json:"icon_key"`
	UnlockedAt         time.Time       `json:"unlocked_at"`
	UnlockContext      json.RawMessage `json:"unlock_context"`
	HoldersCount       int             `json:"holders_count"`
	EligibleUsersCount int             `json:"eligible_users_count"`
	RarityPercent      *float64        `json:"rarity_percent"`
	RarityTier         *string         `json:"rarity_tier"`
}

// ComparisonResponse matches AchievementComparisonResponse.
type ComparisonResponse struct {
	Shared     []ComparedItem `json:"shared"`
	OnlyViewer []ComparedItem `json:"only_viewer"`
	OnlyTarget []ComparedItem `json:"only_target"`
}