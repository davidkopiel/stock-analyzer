package notifiers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/davidko/stock-analyzer/internal/httpclient"
)

// Telegram sends messages via the Bot API (https://core.telegram.org/bots/api#sendmessage).
type Telegram struct {
	httpClient *http.Client
	token      string
	chatID     string
}

// NewTelegram returns a notifier; Send is a no-op when token or chatID is empty.
// TLS behaviour (skip-verify for corporate proxies) is controlled via httpclient.
func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{
		httpClient: httpclient.New(20 * time.Second),
		token:      strings.TrimSpace(token),
		chatID:     strings.TrimSpace(chatID),
	}
}

// Enabled is true when credentials are present.
func (t *Telegram) Enabled() bool {
	return t != nil && t.token != "" && t.chatID != ""
}

// Send delivers plain-text message to the configured chat.
func (t *Telegram) Send(ctx context.Context, text string) error {
	if t == nil || !t.Enabled() {
		return nil
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}
	endpoint := "https://api.telegram.org/bot" + t.token + "/sendMessage"
	form := url.Values{}
	form.Set("chat_id", t.chatID)
	form.Set("text", text)
	form.Set("disable_web_page_preview", "true")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := t.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram: status %d: %s", res.StatusCode, truncate(string(body), 400))
	}

	var env struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(body, &env); err == nil && !env.OK {
		return fmt.Errorf("telegram: %s", env.Description)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
