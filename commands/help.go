package commands

import (
	"DndFluxerBot/global"
	"DndFluxerBot/handlers"
	"DndFluxerBot/markdown"
	"cmp"
	"context"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/invaliduser231/fluxer-go"
)

func init() {
	usage := "## Usage\n" +
		"```" + global.CommandPrefix + "help [<command>]```\n" +
		"## Parameters\n" +
		"- `command` - Command to show its usage page.\n" +
		"> [!TIP]\n" +
		"> If you reply to the bot you can run a command directly without having to type in the command prefix (`" + global.CommandPrefix + "`)"

	handlers.RegisterCommand("help", Help, "Shows all available commands", -math.MaxInt, []string{"h"}, usage)
}

var helpMessage string

func InitializeHelp() {
	names := make([]string, 0, len(handlers.CommandRegistry))

	for name, cmd := range handlers.CommandRegistry {
		if cmd.CommandType == handlers.Normal {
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

		var sendAliases string

		if len(cmd.Aliases) > 0 {
			aliases := make([]string, 0, len(cmd.Aliases))
			for _, alias := range cmd.Aliases {
				aliases = append(aliases, "`"+alias+"`")
			}
			sendAliases = strings.Join(aliases, ", ")
		}

		rows = append(rows, []string{
			"`" + name + "`",
			sendAliases,
			cmd.HelpMessage,
		})
	}

	helpMessage = "## 📖 Available Commands\n" +
		markdown.CreateMarkdownTable(markdown.Table{
			Headers: []string{"Command", "Aliases", "Description"},
			Rows:    rows,
		})
}

func Help(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
	showUsage handlers.ShowUsageFunc,
	usageString string,
) {
	if len(args) > 0 {
		commandName := strings.Join(args, " ")

		cmd, exists := handlers.CommandRegistry[commandName]
		if !exists || cmd.CommandType == handlers.Hidden {
			_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
				Content: "> [!CAUTION]\n> Command `" + commandName + "` not found.",
			})
			if err != nil {
				log.Println("Command error:", err)
			}
			return
		}

		cmd.Usage(ctx, client, m)
		return
	}

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: usageString + "\n\n" + helpMessage,
	})

	if err != nil {
		log.Println("Command error:", err)
	}
}
