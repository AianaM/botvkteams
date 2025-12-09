package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/AianaM/botvkteams"
	"github.com/AianaM/botvkteams/internal/client"
)

func main() {
	pollTime := 600
	vkbot := botvkteams.New(
		client.New(time.Second*time.Duration(pollTime+10), []client.Interceptor{
			botvkteams.AuthTokenInterceptor(os.Getenv("BOT_TOKEN")),
			client.HostUrlInterceptor("myteam.mail.ru", "/bot/v1", "https"),
			client.LoggingInterceptor(),
			client.RetryInterceptor(3, client.DefaultShouldRetry, client.ExponentialBackoff),
			client.IdentifierInterceptor(),
		}),
	)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eventsConfig := vkbot.StartEventsGet(ctx, 0, 600)
	log.Println("Start listen events")

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt)

	go func() {
		select {
		case <-ctx.Done():
			return
		case <-sigint:
			log.Println("Received interrupt signal")
			cancel()
		}
	}()

	for events := range eventsConfig.EventsChan {
		for _, v := range events.Events {
			vkbot.SendText(
				context.Background(),
				botvkteams.SendTextPayload{
					ChatId:    v.Payload.Chat.ChatId,
					Text:      "Answer to " + v.Payload.Text,
					ParseMode: botvkteams.Text,
				},
			)
		}
	}
	log.Println("Shutdown complete")
}
