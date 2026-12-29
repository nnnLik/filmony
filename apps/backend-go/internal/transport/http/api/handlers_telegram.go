package api

import (
	"encoding/json"
	"net/http"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/telegram"
)

func (d *Deps) handleTelegramWebhook(w http.ResponseWriter, r *http.Request) {
	var update telegram.Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		apijson.DetailError(w, http.StatusBadRequest, "invalid update")
		return
	}
	if update.InlineQuery == nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	if !telegram.AllowInlineQuery(update.InlineQuery.From.ID) {
		_ = telegram.AnswerInlineQuery(r.Context(), d.TelegramAPIBase, d.TelegramBotToken, update.InlineQuery.ID, nil)
		w.WriteHeader(http.StatusOK)
		return
	}
	if d.DB == nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	results, err := telegram.BuildInlineResults(
		r.Context(),
		d.DB.Pool,
		update.InlineQuery.From.ID,
		update.InlineQuery.Query,
		d.TelegramBotUsername,
	)
	if err != nil {
		d.Logger.Error("inline query", "err", err)
		results = nil
	}
	if err := telegram.AnswerInlineQuery(r.Context(), d.TelegramAPIBase, d.TelegramBotToken, update.InlineQuery.ID, results); err != nil {
		d.Logger.Error("answer inline query", "err", err)
	}
	w.WriteHeader(http.StatusOK)
}
