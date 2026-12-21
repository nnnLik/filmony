package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidLoginWidget when Telegram Login Widget hash fails.
var ErrInvalidLoginWidget = errors.New("invalid telegram login widget data")

// VerifyTelegramLoginWidget validates widget callback fields.
func VerifyTelegramLoginWidget(
	botToken string,
	userID int64,
	authDate int64,
	hashValue string,
	firstName, lastName, username, photoURL *string,
	maxAgeSeconds int,
) (TelegramProfile, error) {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 900
	}
	hashValue = strings.TrimSpace(hashValue)
	if hashValue == "" {
		return TelegramProfile{}, ErrInvalidLoginWidget
	}
	if authDate < 1 {
		return TelegramProfile{}, ErrInvalidLoginWidget
	}
	now := time.Now().Unix()
	if now-authDate > int64(maxAgeSeconds) || authDate > now+60 {
		return TelegramProfile{}, ErrInvalidLoginWidget
	}
	fields := map[string]string{
		"id":        strconv.FormatInt(userID, 10),
		"auth_date": strconv.FormatInt(authDate, 10),
	}
	if firstName != nil {
		fields["first_name"] = *firstName
	}
	if lastName != nil {
		fields["last_name"] = *lastName
	}
	if username != nil {
		fields["username"] = *username
	}
	if photoURL != nil {
		fields["photo_url"] = *photoURL
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(fields[k])
	}
	dataCheckString := b.String()
	secretKey := sha256.Sum256([]byte(botToken))
	calculated := hmac.New(sha256.New, secretKey[:])
	calculated.Write([]byte(dataCheckString))
	calcHex := hex.EncodeToString(calculated.Sum(nil))
	if !hmac.Equal([]byte(calcHex), []byte(hashValue)) {
		return TelegramProfile{}, ErrInvalidLoginWidget
	}
	if userID < 1 {
		return TelegramProfile{}, ErrInvalidLoginWidget
	}
	return TelegramProfile{
		TelegramUserID: userID,
		Username:       username,
		FirstName:      firstName,
		LastName:       lastName,
		PhotoURL:       photoURL,
	}, nil
}
