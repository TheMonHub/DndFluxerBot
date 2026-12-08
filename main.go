package main

import (
	"DndFluxerBot/commands"
	"DndFluxerBot/ent"
	"DndFluxerBot/global"
	"context"
	"log"
	"os"
	"sort"
	"strings"

	_ "DndFluxerBot/commands"
	"DndFluxerBot/handlers"

	"entgo.io/ent/dialect"
	"github.com/hbollon/go-edlib"
	"github.com/invaliduser231/fluxer-go"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()

	_ = godotenv.Load()
	if os.Getenv("FLUXER_BOT_TOKEN") == "" {
		log.Fatal("FLUXER_BOT_TOKEN is not set")
	}
	client := fluxer.NewClient(os.Getenv("FLUXER_BOT_TOKEN"))
	router := fluxer.NewRouter()

	fluxer.On(router, func(m *fluxer.MessageCreate) {
		if m.Author.Bot {
			return
		}

		bot := global.Session.User()

		isCommand := strings.HasPrefix(m.Content, global.CompareCommandPrefix)
		isReplyToMe := m.ReferencedMessage != nil &&
			m.ReferencedMessage.Author.ID == bot.ID

		if !isCommand && !isReplyToMe {
			return
		}

		trimmed := strings.TrimSpace(
			strings.TrimPrefix(m.Content, global.CompareCommandPrefix),
		)

		if trimmed == "" && isCommand {
			help := handlers.CommandRegistry["help"]
			go help.Handler(
				ctx,
				client,
				m,
				[]string{},
				help.Usage,
				help.UsageString,
			)
			return
		}

		normalized := strings.Join(strings.Fields(trimmed), " ")
		lowerNormalized := strings.ToLower(normalized)

		keys := make([]string, 0, len(handlers.CommandRegistry))

		for name, cmd := range handlers.CommandRegistry {
			if cmd.CommandType != handlers.Hidden {
				keys = append(keys, name)
			}
		}

		sort.Slice(keys, func(i, j int) bool {
			return len(keys[i]) > len(keys[j])
		})

		var matchedName string
		var matchedHandler handlers.CommandHandler
		var matchedUsage handlers.ShowUsageFunc
		var matchedUsageString string

		for _, cmd := range keys {
			cmdLower := strings.ToLower(cmd)

			if lowerNormalized == cmdLower ||
				strings.HasPrefix(lowerNormalized, cmdLower+" ") {

				entry := handlers.CommandRegistry[cmd]

				matchedName = cmd
				matchedHandler = entry.Handler
				matchedUsage = entry.Usage
				matchedUsageString = entry.UsageString
				break
			}
		}

		if matchedHandler != nil {
			rawArgs := strings.TrimSpace(normalized[len(matchedName):])
			var args []string
			if rawArgs != "" {
				args = strings.Fields(rawArgs)
			}

			go matchedHandler(
				ctx,
				client,
				m,
				args,
				matchedUsage,
				matchedUsageString,
			)

			return
		}

		if isCommand && !isReplyToMe {
			fields := strings.Fields(trimmed)
			if len(fields) == 0 {
				return
			}

			unknown := global.CommandPrefix + fields[0]

			go func() {
				keysWithPrefix := make([]string, 0, len(keys))
				for _, key := range keys {
					keysWithPrefix = append(keysWithPrefix, global.CommandPrefix+key)
				}

				match, err := edlib.FuzzySearchThreshold(
					unknown,
					keysWithPrefix,
					0.6,
					edlib.DamerauLevenshtein,
				)
				if err != nil {
					log.Println("Edlib error:", err)
					return
				}

				content := "> [!CAUTION]\n> Unknown command: `" + unknown + "`"

				if match != "" {
					content += "\n> Did you mean `" + match + "`?"
				}

				_, err = client.Reply(ctx, &m.Message, fluxer.MessageSend{
					Content: content,
				})
				if err != nil {
					log.Println("Command error:", err)
				}
			}()
		}
	})

	sqlClient, err := ent.Open(dialect.SQLite, "file:bot.db?_fk=1&_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		log.Fatalf("Failed to open connection to sqlite: %v", err)
	}
	defer func(sqlClient *ent.Client) {
		err := sqlClient.Close()
		if err != nil {
			print("Failed to close DB connection")
		}
	}(sqlClient)

	if err := sqlClient.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	global.Database = sqlClient

	commands.InitializeHelp()

	global.Session = &fluxer.Session{Token: client.Token, Handler: router.Handle}
	log.Fatal(global.Session.Run(ctx))
}
