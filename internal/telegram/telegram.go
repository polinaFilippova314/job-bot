// Package telegram sends messages through the Telegram Bot API.
package telegram

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/polinaFilippova314/job-bot/internal/job"
)

const apiBase = "https://api.telegram.org/bot"

// Client sends messages to one chat.
type Client struct {
	token  string
	chatID string
	http   *http.Client
}

// New creates a client. token comes from @BotFather, chatID is your own chat with the bot.
func New(token, chatID string) *Client {
	return &Client{
		token:  token,
		chatID: chatID,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

// apiResponse is the common envelope of every Bot API answer.
type apiResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

// Send posts an HTML-formatted message.
func (c *Client) Send(text string) error {
	form := url.Values{}
	form.Set("chat_id", c.chatID)
	form.Set("text", text)
	form.Set("parse_mode", "HTML")
	form.Set("disable_web_page_preview", "true")

	resp, err := c.http.PostForm(apiBase+c.token+"/sendMessage", form)
	if err != nil {
		// Do not wrap err as-is: the URL inside it contains the secret token.
		return fmt.Errorf("telegram: request failed: %s", redact(err.Error(), c.token))
	}
	defer resp.Body.Close()

	var r apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("telegram: decode response (status %d): %w", resp.StatusCode, err)
	}
	if !r.OK {
		return fmt.Errorf("telegram: %s (status %d)", r.Description, resp.StatusCode)
	}
	return nil
}

// FormatJob builds the message text for one vacancy.
func FormatJob(j job.Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<b>%s</b>\n", html.EscapeString(j.Title))
	fmt.Fprintf(&b, "🏢 %s\n", html.EscapeString(j.Company))

	if len(j.Seniority) > 0 {
		fmt.Fprintf(&b, "📈 %s\n", html.EscapeString(strings.Join(j.Seniority, ", ")))
	}

	where := "🌍 Anywhere"
	if len(j.Locations) > 0 && len(j.Locations) <= 5 {
		where = "📍 " + strings.Join(j.Locations, ", ")
	} else if len(j.Locations) > 5 {
		where = fmt.Sprintf("📍 %d countries incl. Finland", len(j.Locations))
	}
	if j.Remote {
		where += " · remote"
	}
	b.WriteString(html.EscapeString(where) + "\n")

	if j.SalaryMin != nil {
		fmt.Fprintf(&b, "💶 from %.0f\n", *j.SalaryMin)
	}
	fmt.Fprintf(&b, "🗓 %s\n\n", j.PublishedAt.Format("2 Jan 2006"))
	fmt.Fprintf(&b, `<a href="%s">Apply</a> · via %s`, html.EscapeString(j.URL), html.EscapeString(j.Source))
	return b.String()
}

func redact(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "<token>")
}
