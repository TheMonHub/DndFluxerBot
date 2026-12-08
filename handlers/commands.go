package handlers

import (
	"context"
	"log"

	"github.com/invaliduser231/fluxer-go"
)

type CommandHandler func(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
	showUsage ShowUsageFunc,
	usageString string,
)

type ShowUsageFunc func(ctx context.Context, client *fluxer.Client, m *fluxer.MessageCreate)

type CommandType int

const (
	Normal CommandType = iota
	Alias
	Hidden
)

type Command struct {
	Handler     CommandHandler
	HelpMessage string
	CommandType CommandType
	Order       int
	Aliases     []string
	Usage       ShowUsageFunc
	UsageString string
}

var CommandRegistry = map[string]Command{}

func RegisterCommand(name string, handler CommandHandler, desc string, order int, aliases []string, usage string) {
	var usageFunc = func(ctx context.Context, client *fluxer.Client, m *fluxer.MessageCreate) {
		var content string
		if usage == "" {
			content = "> [!WARNING]\n> This command doesn't have any usage information."
		} else {
			content = usage
		}

		_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
			Content: content,
		})
		if err != nil {
			log.Println("Show usage error:", err)
		}
	}

	CommandRegistry[name] = Command{
		Handler:     handler,
		HelpMessage: desc,
		CommandType: Normal,
		Order:       order,
		Aliases:     aliases,
		Usage:       usageFunc,
		UsageString: usage,
	}

	for _, v := range aliases {
		CommandRegistry[v] = Command{
			Handler:     handler,
			CommandType: Alias,
			Usage:       usageFunc,
			UsageString: usage,
		}
	}
}

func RegisterHiddenCommand(name string, handler CommandHandler, aliases []string) {
	CommandRegistry[name] = Command{
		Handler:     handler,
		CommandType: Hidden,
		Aliases:     aliases,
	}
	for _, v := range aliases {
		CommandRegistry[v] = Command{
			Handler:     handler,
			CommandType: Hidden,
		}
	}
}
