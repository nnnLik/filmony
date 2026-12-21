package engagement

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Env holds dependencies for engagement notification runners.
type Env struct {
	Pool        *pgxpool.Pool
	BotToken    string
	BotUsername string
}
