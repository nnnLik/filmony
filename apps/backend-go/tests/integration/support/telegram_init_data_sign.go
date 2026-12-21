package support

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TestTelegramBotToken is used by integration tests for signed initData.
const TestTelegramBotToken = "integration-test-bot-token"

// SignTelegramInitData builds HMAC-valid Mini App initData for tests.
func SignTelegramInitData(botToken string, telegramUserID int64) string {
	authDate := time.Now().Unix()
	userJSON, _ := json.Marshal(map[string]any{
		"id":         telegramUserID,
		"first_name": "Test",
		"username":   fmt.Sprintf("user%d", telegramUserID),
	})
	data := map[string]string{
		"auth_date": strconv.FormatInt(authDate, 10),
		"user":      string(userJSON),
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
	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(botToken))
	calculated := hmac.New(sha256.New, secretKey.Sum(nil))
	calculated.Write([]byte(b.String()))
	data["hash"] = hex.EncodeToString(calculated.Sum(nil))

	vals := url.Values{}
	for k, v := range data {
		vals.Set(k, v)
	}
	return vals.Encode()
}
