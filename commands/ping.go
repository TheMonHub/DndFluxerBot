package commands

import (
	"DndFluxerBot/global"
	"DndFluxerBot/markdown"
	"context"
	"log"
	"math"
	"strconv"
	"time"

	"DndFluxerBot/handlers"

	"github.com/invaliduser231/fluxer-go"
)

func init() {
	handlers.RegisterCommand("ping", Ping, "Ping the bot", -math.MaxInt+1, []string{"p"}, "")
}

func Ping(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
	showUsage handlers.ShowUsageFunc,
	usageString string,
) {
	start := time.Now()
	_, err := client.CurrentUser(ctx)
	if err != nil {
		return
	}

	apiLatency := time.Since(start)
	gatewayLatency := global.Session.Latency()

	gatewayPing := "Measuring"

	if gatewayLatency.Nanoseconds() > 0 {
		gatewayPing = strconv.FormatInt(gatewayLatency.Milliseconds(), 10) + "ms"
	}

	_, err = client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: "## 🏓 Pong!\n" + markdown.CreateMarkdownTable(markdown.Table{
			Headers: []string{"Endpoint", "Ping"},
			Rows: [][]string{
				{"API", strconv.FormatInt(apiLatency.Milliseconds(), 10) + "ms"},
				{"Gateway", gatewayPing},
			},
		}),
	})
	if err != nil {
		log.Println("Command error:", err)
	}
}
