package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TelegramProfile is verified Telegram user payload.
type TelegramProfile struct {
	TelegramUserID int64
	Username       *string
	FirstName      *string
	LastName       *string
	PhotoURL       *string
	LanguageCode   *string
}

// ErrInvalidInitData when initData fails validation.
var ErrInvalidInitData = errors.New("invalid init data")

// VerifyTelegramInitData validates Mini App initData per Telegram WebApp docs.
func VerifyTelegramInitData(botToken, initData string, maxAgeSeconds int) (TelegramProfile, error) {
	if maxAgeSeconds <= 0 {
		maxAgeSeconds = 900
	}
	initData = strings.TrimSpace(initData)
	if initData == "" {
		return TelegramProfile{}, ErrInvalidInitData
	}
	pairs, err := url.ParseQuery(initData)
	if err != nil {
		return TelegramProfile{}, ErrInvalidInitData
	}
	data := make(map[string]string, len(pairs))
	for k, vs := range pairs {
		if len(vs) == 0 {
			data[k] = ""
		} else {
			data[k] = vs[0]
		}
	}
	receivedHash, ok := data["hash"]
	if !ok || receivedHash == "" {
		return TelegramProfile{}, ErrInvalidInitData
	}
	delete(data, "hash")

	authDateRaw, ok := data["auth_date"]
	if !ok {
		return TelegramProfile{}, ErrInvalidInitData
	}
	authDate, err := strconv.ParseInt(authDateRaw, 10, 64)
	if err != nil {
		return TelegramProfile{}, ErrInvalidInitData
	}
	now := time.Now().Unix()
	if now-authDate > int64(maxAgeSeconds) || authDate > now+60 {
		return TelegramProfile{}, ErrInvalidInitData
	}

	keys := make([]string, 0, len(data))
	for k := range data {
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
		b.WriteString(data[k])
	}
	dataCheckString := b.String()

	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(botToken))
	calculated := hmac.New(sha256.New, secretKey.Sum(nil))
	calculated.Write([]byte(dataCheckString))
	calcHex := hex.EncodeToString(calculated.Sum(nil))
	if !hmac.Equal([]byte(calcHex), []byte(receivedHash)) {
		return TelegramProfile{}, ErrInvalidInitData
	}

	userRaw, ok := data["user"]
	if !ok || userRaw == "" {
		return TelegramProfile{}, ErrInvalidInitData
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(userRaw), &payload); err != nil {
		return TelegramProfile{}, ErrInvalidInitData
	}
	idRaw, ok := payload["id"]
	if !ok {
		return TelegramProfile{}, ErrInvalidInitData
	}
	var tid int64
	switch v := idRaw.(type) {
	case float64:
		tid = int64(v)
	case json.Number:
		tid, err = v.Int64()
		if err != nil {
			return TelegramProfile{}, ErrInvalidInitData
		}
	default:
		return TelegramProfile{}, ErrInvalidInitData
	}
	if tid < 1 {
		return TelegramProfile{}, ErrInvalidInitData
	}
	prof := TelegramProfile{TelegramUserID: tid}
	prof.Username = strPtr(payload["username"])
	prof.FirstName = strPtr(payload["first_name"])
	prof.LastName = strPtr(payload["last_name"])
	prof.PhotoURL = strPtr(payload["photo_url"])
	prof.LanguageCode = strPtr(payload["language_code"])
	return prof, nil
}

func strPtr(v any) *string {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return &t
	default:
		s := fmt.Sprint(v)
		if s == "" {
			return nil
		}
		return &s
	}
}
