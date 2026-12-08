package commands

import (
	"DndFluxerBot/global"
	"DndFluxerBot/handlers"
	"DndFluxerBot/helper"
	"DndFluxerBot/markdown"
	"context"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/invaliduser231/fluxer-go"
)

func init() {
	usage := "## Usage\n" +
		"```" + global.CommandPrefix + "roll [hidden] <notation>```\n" +
		"## Parameters\n" +
		"- `hidden` - Hide the result and send it through direct message.\n" +
		"- `notation` - Dice notations (e.g., `1d20`, `2d6+3`, `1d8-4`).\n\n" +
		"| Notation   | Supported        |\n" +
		"| ---------- | ---------------- |\n" +
		"| Count      | 1-100            |\n" +
		"| Sides      | 2-100            |\n" +
		"| Modes      | 'kh', 'kl', 'dl' |\n" +
		"| Arithmetic | '+', '-'         |"

	handlers.RegisterCommand("roll", Roll, "Roll a dice using provided notation", 0, []string{"dice", "die", "d", "r"}, usage)

	handlers.RegisterCommand("d4", rollDie(4), "Roll a 1d4", math.MaxInt-6, []string{}, "")
	handlers.RegisterCommand("d6", rollDie(6), "Roll a 1d6", math.MaxInt-5, []string{}, "")
	handlers.RegisterCommand("d8", rollDie(8), "Roll a 1d8", math.MaxInt-4, []string{}, "")
	handlers.RegisterCommand("d10", rollDie(10), "Roll a 1d10", math.MaxInt-3, []string{}, "")
	handlers.RegisterCommand("d12", rollDie(12), "Roll a 1d12", math.MaxInt-2, []string{}, "")
	handlers.RegisterCommand("d20", rollDie(20), "Roll a 1d20", math.MaxInt-1, []string{}, "")
	handlers.RegisterCommand("d100", rollDie(100), "Roll a 1d100", math.MaxInt, []string{}, "")
}

func rollDie(sides int) func(context.Context, *fluxer.Client, *fluxer.MessageCreate, []string) {
	return func(ctx context.Context, client *fluxer.Client, m *fluxer.MessageCreate, args []string) {
		result := rand.IntN(sides) + 1
		_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
			Content: strconv.Itoa(result),
		})
		if err != nil {
			log.Println("Command error:", err)
		}
	}
}

type KeepDrop int

const (
	KeepAll KeepDrop = iota
	KeepHighest
	KeepLowest
	DropLowest
)

func parseDice(s string) (count, sides int, mode KeepDrop, mod int, ok bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	before, after, found := strings.Cut(s, "d")
	if !found {
		return 0, 0, KeepAll, 0, false
	}

	count, err := strconv.Atoi(before)
	if err != nil || count < 1 || count > 100 {
		return 0, 0, KeepAll, 0, false
	}

	var modStr string
	if left, right, ok := strings.Cut(after, "kh"); ok {
		after, modStr, mode = left, right, KeepHighest
	} else if left, right, ok := strings.Cut(after, "kl"); ok {
		after, modStr, mode = left, right, KeepLowest
	} else if left, right, ok := strings.Cut(after, "dl"); ok {
		after, modStr, mode = left, right, DropLowest
	}

	sides, err = strconv.Atoi(after)
	if err != nil || sides < 2 || sides > 100 {
		return 0, 0, KeepAll, 0, false
	}

	if mode != KeepAll {
		mod, err = strconv.Atoi(modStr)
		if err != nil || mod <= 0 || mod >= count {
			return 0, 0, KeepAll, 0, false
		}
	}

	return count, sides, mode, mod, true
}

func Roll(
	ctx context.Context,
	client *fluxer.Client,
	m *fluxer.MessageCreate,
	args []string,
) {
	usage := handlers.GetCommandUsage("roll")
	if len(args) == 0 || len(args) > 2 {
		_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{Content: usage})
		if err != nil {
			log.Println("Command error:", err)
		}
		return
	}

	isHidden := false

	if len(args) > 1 {
		isHidden = strings.EqualFold(args[0], "hidden")
		if isHidden {
			args = args[1:]
		}
	}

	diceArg := strings.Join(args, "")
	diceArg = strings.ReplaceAll(diceArg, " ", "")
	diceArg = strings.ReplaceAll(diceArg, "-", "+-")
	diceOrMods := strings.Split(diceArg, "+")

	results := make([]int, len(diceOrMods))
	details := make([]string, len(diceOrMods))

	for i := range diceOrMods {
		term := strings.TrimSpace(diceOrMods[i])
		if term == "" {
			continue
		}

		sign := 1
		if strings.HasPrefix(term, "-") {
			sign = -1
			term = strings.TrimSpace(strings.TrimPrefix(term, "-"))
		}

		modifier, err := strconv.Atoi(term)
		if err != nil {
			count, side, mode, mod, ok := parseDice(term)
			if !ok {
				_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{Content: usage})
				if err != nil {
					log.Println("Command error:", err)
				}
				return
			}

			rolls := make([]int, count)
			for j := range count {
				rolls[j] = rand.IntN(side) + 1
			}
			slices.Sort(rolls)

			var kept, dropped []int
			switch mode {
			case KeepHighest:
				kept = rolls[len(rolls)-mod:]
				dropped = rolls[:len(rolls)-mod]
			case KeepLowest:
				kept = rolls[:mod]
				dropped = rolls[mod:]
			case DropLowest:
				kept = rolls[mod:]
				dropped = rolls[:mod]
			default:
				kept = rolls
			}

			slices.Reverse(kept)
			slices.Reverse(dropped)

			total := 0
			rollParts := make([]string, 0, count)
			for _, v := range kept {
				total += v
				rollParts = append(rollParts, "**"+strconv.Itoa(v)+"**")
			}
			for _, v := range dropped {
				rollParts = append(rollParts, "~~"+strconv.Itoa(v)+"~~")
			}

			termTotal := sign * total
			results[i] = termTotal
			details[i] = strconv.Itoa(termTotal)
			if len(rollParts) > 1 {
				details[i] = details[i] + " (" + strings.Join(rollParts, ", ") + ")"
			}
			continue
		}

		termTotal := sign * modifier
		results[i] = termTotal
		details[i] = strconv.Itoa(termTotal)
	}

	var rows [][]string
	runningTotal := 0

	for i, term := range diceOrMods {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}

		runningTotal += results[i]
		rows = append(rows, []string{
			term,
			details[i],
			strconv.Itoa(runningTotal),
		})
	}

	rows = append(rows, []string{
		"**Total**",
		"",
		"**" + strconv.Itoa(runningTotal) + "**",
	})

	if isHidden {
		dm, err := client.CreateDM(ctx, m.Author.ID)
		if err != nil {
			return
		}

		_, err = client.SendMessage(ctx, dm.ID, fluxer.MessageSend{
			Content: "-# ┌─── Replying to " + helper.MessageLink("https://fluxer.app", m.GuildID, m.ChannelID, m.ID) + "\n" +
				markdown.CreateMarkdownTable(markdown.Table{
					Headers: []string{"Die/Modifier", "Value", "Total"},
					Rows:    rows,
				}),
			Flags: fluxer.FlagSuppressEmbeds,
		})
		if err != nil {
			_, _ = client.Reply(ctx, &m.Message, fluxer.MessageSend{
				Content: "> [!CAUTION]\n> Cannot send direct message: " + err.Error(),
			})
		} else {
			_, _ = client.Reply(ctx, &m.Message, fluxer.MessageSend{
				Content: "Sent the result into your direct message.",
			})
		}
		return
	}

	_, err := client.Reply(ctx, &m.Message, fluxer.MessageSend{
		Content: markdown.CreateMarkdownTable(markdown.Table{
			Headers: []string{"Die/Modifier", "Value", "Total"},
			Rows:    rows,
		}),
	})
	if err != nil {
		_, _ = client.Reply(ctx, &m.Message, fluxer.MessageSend{
			Content: "> [!CAUTION]\n> Command error: " + err.Error(),
		})
	}
}
