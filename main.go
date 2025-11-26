package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/AianaM/botvkteams/internal/bot"
	"github.com/AianaM/botvkteams/internal/client"
)

func main() {
	pollTime := 600
	vkbot := bot.New(
		client.New(time.Second*time.Duration(pollTime+10), []client.Interceptor{
			client.RetryInterceptor(3, client.DefaultShouldRetry, client.ExponentialBackoff),
		}),
		"https://myteam.mail.ru/bot/v1/",
		os.Getenv("BOT_TOKEN"),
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
		// TODO: logic
		log.Println(events)
	}
	log.Println("Shutdown complete")
}
