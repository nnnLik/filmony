package auth

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/user"
)

func pgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func fromPgUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

func pgTextPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func userProfileFromAuthRow(
	id pgtype.UUID,
	telegramUserID int64,
	username, firstName, lastName, photoURL, languageCode pgtype.Text,
) user.Profile {
	return user.Profile{
		ID:             fromPgUUID(id),
		TelegramUserID: telegramUserID,
		Username:       textPtr(username),
		FirstName:      textPtr(firstName),
		LastName:       textPtr(lastName),
		PhotoURL:       textPtr(photoURL),
		LanguageCode:   textPtr(languageCode),
	}
}

func userProfileFromIDRow(row db.GetUserAuthProfileByIDRow) user.Profile {
	return userProfileFromAuthRow(row.ID, row.TelegramUserID, row.Username, row.FirstName, row.LastName, row.PhotoUrl, row.LanguageCode)
}

func userProfileFromTelegramRow(row db.GetUserAuthProfileByTelegramUserIDRow) user.Profile {
	return userProfileFromAuthRow(row.ID, row.TelegramUserID, row.Username, row.FirstName, row.LastName, row.PhotoUrl, row.LanguageCode)
}

func userProfileFromInsertRow(row db.InsertUserFromTelegramProfileRow) user.Profile {
	return userProfileFromAuthRow(row.ID, row.TelegramUserID, row.Username, row.FirstName, row.LastName, row.PhotoUrl, row.LanguageCode)
}

func telegramProfileFromGateRow(row db.GetGateAccessRequestTelegramProfileRow) TelegramProfile {
	return TelegramProfile{
		TelegramUserID: row.TelegramUserID,
		Username:       textPtr(row.Username),
		FirstName:      textPtr(row.FirstName),
		LastName:       textPtr(row.LastName),
		PhotoURL:       textPtr(row.PhotoUrl),
		LanguageCode:   textPtr(row.LanguageCode),
	}
}
