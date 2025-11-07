package bot

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func NewBot(token string) (*tgbotapi.BotAPI, error) {
    if token == "" {
        return nil, fmt.Errorf("token cannot be empty")
    }
    
    bot, err := tgbotapi.NewBotAPI(token)
    if err != nil {
        return nil, fmt.Errorf("create bot: %w", err)
    }
    
    bot.Debug = true
    return bot, nil
}