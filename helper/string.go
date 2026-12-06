package helper

import (
	"fmt"
	"strings"
)

func MessageLink(baseURL, guildID, channelID, messageID string) string {
	if guildID == "" {
		guildID = "@me"
	}
	return fmt.Sprintf("%s/channels/%s/%s/%s", strings.TrimRight(baseURL, "/"), guildID, channelID, messageID)
}
