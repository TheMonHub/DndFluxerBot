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
		"## How to Read Usage\n" +
		"Every command's usage page starts with a usage pattern showing how to type it.\n\n" +
		"### Syntax Symbols\n" +
		"- `<placeholder>` - **Required value.** Replace this with your own input (do not type the literal word).\n" +
		"- `[keyword]` - **Optional keyword.** Type this exact word if you want to use it, or leave it out.\n" +
		"- `[<placeholder>]` - **Optional value.** You can leave this out, or replace it with your own input.\n\n" +
		"*Do not include the `< >` or `[ ]` brackets when running a command.*\n" +
		"*Most of the time, order of the parameter cannot be swapped around unless stated otherwise.*\n\n" +
		"### Example\n" +
		"Given the usage: `" + global.CommandPrefix + "roll [hidden] <notation>`\n" +
		"- `" + global.CommandPrefix + "roll 1d20`\n" +
		"- `" + global.CommandPrefix + "roll hidden 2d6+3`\n\n" +
		"> [!TIP]\n" +
		"> If you reply to the bot you can run a command directly without having to type in the command prefix (" + global.CompareCommandPrefix + ")"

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
			global.CommandPrefix + name,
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
