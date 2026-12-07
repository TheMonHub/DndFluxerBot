package commands

import (
	"DndFluxerBot/global"
	"DndFluxerBot/handlers"
	"DndFluxerBot/markdown"
	"cmp"
	"context"
	"log"
	"slices"
	"strings"

	"github.com/invaliduser231/fluxer-go"
)

func init() {
	handlers.RegisterCommand("help", Help, "Shows all available commands", 0)
}

func Help(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
) {
	names := make([]string, 0, len(handlers.CommandRegistry))
	for name, cmd := range handlers.CommandRegistry {
		if !cmd.Hidden {
			names = append(names, name)
		}
	}

	slices.SortFunc(names, func(a, b string) int {
		cmdA := handlers.CommandRegistry[a]
		cmdB := handlers.CommandRegistry[b]

		return cmp.Or(
			cmp.Compare(cmdA.Order, cmdB.Order),
			strings.Compare(a, b),
		)
	})

	rows := make([][]string, 0, len(names))
	for _, name := range names {
		cmd := handlers.CommandRegistry[name]

		desc := "No description provided"
		if cmd.HelpMessage != "" {
			desc = cmd.HelpMessage
		}

		rows = append(rows, []string{global.CommandPrefix + name, desc})
	}

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: "## 📖 Available Commands\n" + markdown.CreateMarkdownTable(markdown.Table{
			Headers: []string{"Command", "Description"},
			Rows:    rows,
		}),
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}
