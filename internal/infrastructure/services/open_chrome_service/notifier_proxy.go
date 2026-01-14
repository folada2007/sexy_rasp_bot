package chrome

import (
	"fmt"
	"net/http"
	"net/url"
)

type TelegramNotifier struct {
	Token  string
	ChatID string
}

func (n *TelegramNotifier) Send(message string) {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.Token)
	
	http.PostForm(apiURL, url.Values{
		"chat_id": {n.ChatID},
		"text":    {message},
	})
}