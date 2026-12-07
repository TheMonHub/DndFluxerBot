package commands

import (
	"DndFluxerBot/handlers"
	"context"
	"log"
	"math/rand/v2"

	"github.com/invaliduser231/fluxer-go"
)

// What am I doing bruh
func init() {
	handlers.RegisterHiddenCommand("fucku", FuckU)
	handlers.RegisterHiddenCommand("fuck u", FuckU)
	handlers.RegisterHiddenCommand("fuck you", FuckU)
	handlers.RegisterHiddenCommand("fuckyou", FuckU)

	handlers.RegisterHiddenCommand("meow", Meow)
	handlers.RegisterHiddenCommand("mew", Meow)
	handlers.RegisterHiddenCommand("moew", Meow)
	handlers.RegisterHiddenCommand("mawo", Meow)
	handlers.RegisterHiddenCommand("nya", Meow)
	handlers.RegisterHiddenCommand("nyaa", Meow)
	handlers.RegisterHiddenCommand("mraow", Meow)
	handlers.RegisterHiddenCommand("mreow", Meow)
	handlers.RegisterHiddenCommand("mroew", Meow)
	handlers.RegisterHiddenCommand("mraw", Meow)
	handlers.RegisterHiddenCommand("maow", Meow)
	handlers.RegisterHiddenCommand("mrow", Meow)
	handlers.RegisterHiddenCommand("mrrp", Meow)
	handlers.RegisterHiddenCommand("cat", Meow)
	handlers.RegisterHiddenCommand("car", Meow)
	handlers.RegisterHiddenCommand("kitty", Meow)
	handlers.RegisterHiddenCommand("gato", Meow)

	handlers.RegisterHiddenCommand("gladly", Gladly)
	handlers.RegisterHiddenCommand("thankyou", Gladly)
	handlers.RegisterHiddenCommand("thanku", Gladly)
	handlers.RegisterHiddenCommand("thank u", Gladly)
	handlers.RegisterHiddenCommand("thank you", Gladly)
	handlers.RegisterHiddenCommand("thanks", Gladly)
}

var fuckUResponses = []string{
	"Fuck you too.",
	"Right back at you.",
	"No, fuck you.",
	"Love you too.",
	"Nahhhhhh.",
}

func FuckU(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
) {
	reply := fuckUResponses[rand.IntN(len(fuckUResponses))]

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: reply,
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}

var meows = []string{
	"Meow!",
	"Meow~",
	"Meow meow!",
	"Mew!",
	"Mew~",
	"Nyaa~",
	"Nya!",
	"Mrrp~",
	"Mrrp!",
	"Prrrt~",
	"Brrrp!",
	"Mrow?",
	"Mrow!",
	"Mrrow~",
	"Purrrrr...",
	"*purrs*",
	"*purrs loudly*",
	"*curls up and purrs*",
	"*sleepy mrrp*",
	"Zzz... mrow...",
	"MEOW!",
	"Meeeeeow~",
	"Maow!",
}

func Meow(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
) {
	msg := meows[rand.IntN(len(meows))]

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: msg + "\n",
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}

func Gladly(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
) {
	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: "You're welcome." + "\n",
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}
