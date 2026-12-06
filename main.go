package main

import (
	"DndFluxerBot/global"
	"context"
	"log"
	"os"
	"strings"

	_ "DndFluxerBot/commands"
	"DndFluxerBot/handlers"

	"github.com/invaliduser231/fluxer-go"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	_ = godotenv.Load()
	client := fluxer.NewClient(os.Getenv("FLUXER_BOT_TOKEN"))
	router := fluxer.NewRouter()

	fluxer.On(router, func(m *fluxer.MessageCreate) {
		parts := strings.Fields(m.Content)

		if len(parts) == 0 || !strings.HasPrefix(parts[0], global.CommandPrefix) {
			return
		}

		name := strings.TrimPrefix(parts[0], global.CommandPrefix)
		args := parts[1:]

		if handler, ok := handlers.CommandRegistry[name]; ok {
			go handler(ctx, client, m, args)
		} else {
			_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
				Content: "Unknown command: " + name,
			})
			if err != nil {
				log.Println("Command error:", err)
			}
		}
	})

	global.Session = &fluxer.Session{Token: client.Token, Handler: router.Handle}
	log.Fatal(global.Session.Run(ctx))
}
