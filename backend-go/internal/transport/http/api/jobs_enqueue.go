package api

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
)

func (d *Deps) enqueue(ctx context.Context, taskType string, payload any) {
	if d.Jobs == nil {
		return
	}
	_ = d.Jobs.EnqueueJSON(ctx, taskType, payload)
}

func recipientUserIDsJSON(ids []uuid.UUID) string {
	if len(ids) == 0 {
		return "[]"
	}
	raw := make([]string, len(ids))
	for i, id := range ids {
		raw[i] = id.String()
	}
	b, _ := json.Marshal(raw)
	return string(b)
}

func (d *Deps) enqueueTelegramActor(ctx context.Context, taskType, actorID string, extra map[string]any) {
	payload := map[string]any{"actor_user_id": actorID}
	for k, v := range extra {
		payload[k] = v
	}
	d.enqueue(ctx, taskType, payload)
}

func excludeUserIDs(ids []uuid.UUID, exclude map[uuid.UUID]struct{}) []uuid.UUID {
	if len(exclude) == 0 {
		return ids
	}
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, skip := exclude[id]; skip {
			continue
		}
		out = append(out, id)
	}
	return out
}

func (d *Deps) listFollowerIDs(ctx context.Context, userID uuid.UUID) []uuid.UUID {
	if d.DB == nil || d.DB.Pool == nil {
		return nil
	}
	rows, err := d.DB.Pool.Query(ctx, `
SELECT follower_user_id FROM user_subscription WHERE following_user_id = $1`, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			continue
		}
		out = append(out, id)
	}
	return out
}