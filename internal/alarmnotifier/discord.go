package alarmnotifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf16"
)

const (
	contentLimit          = 2000
	embedTitleLimit       = 256
	embedDescriptionLimit = 4096
)

type webhookPayload struct {
	Content string  `json:"content"`
	Embeds  []embed `json:"embeds"`
}

type embed struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Color       int    `json:"color"`
}

type discordClient struct {
	httpClient *http.Client
	webhookURL string
}

func newDiscordClient(httpClient *http.Client, webhookURL string) *discordClient {
	return &discordClient{httpClient: httpClient, webhookURL: webhookURL}
}

func (c *discordClient) SendAlarm(ctx context.Context, alarm Alarm, environmentName string) error {
	body, err := json.Marshal(webhookPayload{
		Content: truncate(fmt.Sprintf("CW alarm **%s** -> `%s`", alarm.AlarmName, alarm.NewStateValue), contentLimit),
		Embeds: []embed{{
			Title:       truncate("CW: "+alarm.NewStateValue, embedTitleLimit),
			Description: truncate(formatPlainText(alarm, environmentName), embedDescriptionLimit),
			Color:       stateColor(alarm.NewStateValue),
		}},
	})
	if err != nil {
		return fmt.Errorf("encode discord payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, withWait(c.webhookURL), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build discord request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("call discord webhook: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode < 200 || response.StatusCode > 299 {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 4<<10))
		return fmt.Errorf("discord webhook returned %d: %s",
			response.StatusCode, truncate(strings.TrimSpace(string(responseBody)), 1024))
	}
	return nil
}

func formatPlainText(alarm Alarm, environmentName string) string {
	var builder strings.Builder
	builder.WriteString("CloudWatch alarm: " + alarm.NewStateValue)
	builder.WriteString("\nAlarm: " + alarm.AlarmName)
	for _, line := range [][2]string{
		{"Env", environmentName},
		{"Region", alarm.Region},
		{"Previous", alarm.OldStateValue},
		{"Time", alarm.StateChangeTime},
		{"Description", alarm.AlarmDescription},
		{"Reason", alarm.NewStateReason},
	} {
		if line[1] != "" {
			builder.WriteString("\n" + line[0] + ": " + line[1])
		}
	}
	return builder.String()
}

func stateColor(state string) int {
	switch strings.ToUpper(state) {
	case "ALARM":
		return 0xed4245
	case "OK":
		return 0x57f287
	default:
		return 0xfee75c
	}
}

func withWait(webhookURL string) string {
	if strings.Contains(webhookURL, "?") {
		return webhookURL + "&wait=true"
	}
	return webhookURL + "?wait=true"
}

func truncate(value string, limit int) string {
	if len(utf16.Encode([]rune(value))) <= limit {
		return value
	}
	units := 0
	for index, r := range value {
		units += utf16.RuneLen(r)
		if units > limit-1 {
			return value[:index] + "…"
		}
	}
	return value
}
