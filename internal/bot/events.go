package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type EventsConfig struct {
	Bot                   BotConfig
	Url                   string
	lastEventID, PollTime int

	EventsChan chan *Events
	Once       sync.Once
}

type Events struct {
	Events []Event `json:"events"`
	BaseResponse
}

type Event struct {
	EventId int     `json:"eventId"`
	Payload Payload `json:"payload"`
	Type    string  `json:"type"`
}

type Payload struct {
	Chat      Chat   `json:"chat"`
	From      From   `json:"from"`
	MsgId     string `json:"msgId"`
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`
}

type Chat struct {
	ChatId string `json:"chatId"`
	Type   string `json:"type"`
}

type From struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	UserId    string `json:"userId"`
}

// pollTime - секунды
// maxNotOk - подряд запросов со статусом не ok
func (b BotConfig) StartEventsGet(ctx context.Context, lastEventID, pollTime int) *EventsConfig {
	path := "/events/get"
	config := EventsConfig{
		Bot:         b,
		Url:         b.HostURL + path,
		lastEventID: lastEventID,
		PollTime:    pollTime,
		EventsChan:  make(chan *Events),
	}
	go func() {
		for {
			resp, err := config.do(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					log.Println("graceful shutdown")
					config.StopEventsGet()
					return
				}
				log.Println("events do:", err)
				continue
			}

			eventsLen := len(resp.Events)
			if eventsLen > 0 {
				lastEventID := resp.Events[eventsLen-1].EventId
				if lastEventID < 1 {
					log.Println("error: lastEventID is", lastEventID, "eventsLen: ", eventsLen)
				} else {
					config.EventsChan <- resp
					config.lastEventID = lastEventID
				}
			}
		}
	}()

	return &config
}

func (config *EventsConfig) StopEventsGet() {
	config.Once.Do(func() {
		close(config.EventsChan)
	})
}

func (e *EventsConfig) do(ctx context.Context) (*Events, error) {
	if req, err := e.Bot.Client.NewRequest(ctx, http.MethodGet, e.Url, nil); err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	} else {
		query := req.URL.Query()
		query.Add("token", e.Bot.Token)
		query.Add("lastEventId", strconv.Itoa(e.lastEventID))
		query.Add("pollTime", strconv.Itoa(e.PollTime))

		req.URL.RawQuery = query.Encode()
		req.Header.Add("Accept", "application/json")

		events := &Events{}

		_, err := e.Bot.Do(req, events)
		return events, err
	}
}
