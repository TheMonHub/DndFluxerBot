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
}

var CommandRegistry = map[string]Command{}

func RegisterCommand(name string, handler CommandHandler, helpMessage string, order int) {
	CommandRegistry[name] = Command{
		Handler:     handler,
		HelpMessage: helpMessage,
		Hidden:      false,
		Order:       order,
	}
}

func RegisterHiddenCommand(name string, handler CommandHandler) {
	CommandRegistry[name] = Command{
		Handler: handler,
		Hidden:  true,
	}
}
