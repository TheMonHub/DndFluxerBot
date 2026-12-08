package handlers

import (
	"context"

	"github.com/invaliduser231/fluxer-go"
)

type CommandHandler func(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
)

type Command struct {
	Handler     CommandHandler
	HelpMessage string
	Hidden      bool
	Order       int
	Aliases     []string
	Usage       string
}

var CommandRegistry = map[string]Command{}

func RegisterCommand(name string, handler CommandHandler, desc string, order int, aliases []string, usage string) {
	CommandRegistry[name] = Command{
		Handler:     handler,
		HelpMessage: desc,
		Hidden:      false,
		Order:       order,
		Aliases:     aliases,
		Usage:       usage,
	}
}

func RegisterHiddenCommand(name string, handler CommandHandler, aliases []string) {
	CommandRegistry[name] = Command{
		Handler: handler,
		Hidden:  true,
		Aliases: aliases,
	}
}

func GetCommandUsage(name string) string {
	return CommandRegistry[name].Usage
}
