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

var CommandRegistry = map[string]CommandHandler{}

func RegisterCommand(name string, handler CommandHandler) {
	CommandRegistry[name] = handler
}
