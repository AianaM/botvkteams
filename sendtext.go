package botvkteams

import (
	"context"
	"log"
	"net/http"
)

type ParseMode string

const (
	Text       ParseMode = "text"
	MarkdownV2           = "MarkdownV2"
	HTML                 = "HTML"
)

type SendTextResponse struct {
	MsgId string `json:"msgId"`
	BaseResponse
}
type SendTextPayload struct {
	ChatId, Text string
	ParseMode    ParseMode
}

func (b Config) SendText(ctx context.Context, payload SendTextPayload) {
	path := "/messages/sendText"
	if req, err := b.Client.NewRequest(ctx, http.MethodGet, path, nil); err != nil {
		log.Println("creating request: %w", err)
	} else {
		query := req.URL.Query()
		query.Add("chatId", payload.ChatId)
		query.Add("text", payload.Text)
		if payload.ParseMode != Text {
			query.Add("parseMode", string(payload.ParseMode))
		}
		req.URL.RawQuery = query.Encode()

		msgId := &SendTextResponse{}

		_, err := b.Do(req, msgId)
		if err != nil {
			log.Println("error SendText:", payload.ChatId, "chatId: ", payload.Text, "parseMode: ", payload.ParseMode)
		}
	}
}
