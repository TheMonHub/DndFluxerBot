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
	handlers.RegisterHiddenCommand("fucku", FuckU, []string{"fuck u", "fuck you", "fuckyou"})

	handlers.RegisterHiddenCommand("meow", Meow, []string{
		"mew",
		"moew",
		"mawo",
		"nya",
		"nyaa",
		"mraow",
		"mreow",
		"mroew",
		"mraw",
		"maow",
		"mrow",
		"mrrp",
		"cat",
		"car",
		"kitty",
		"gato",
	})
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
	showUsage handlers.ShowUsageFunc,
	usageString string,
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
	showUsage handlers.ShowUsageFunc,
	usageString string,
) {
	msg := meows[rand.IntN(len(meows))]

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: msg + "\n",
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}
