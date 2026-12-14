package alarmnotifier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/observability"
)

type Alarm struct {
	AlarmName        string `json:"AlarmName"`
	AlarmDescription string `json:"AlarmDescription"`
	NewStateValue    string `json:"NewStateValue"`
	NewStateReason   string `json:"NewStateReason"`
	StateChangeTime  string `json:"StateChangeTime"`
	Region           string `json:"Region"`
	OldStateValue    string `json:"OldStateValue"`
}

type Handler struct {
	discord       *DiscordClient
	observability config.Observability
}

func NewHandler(discord *DiscordClient, options config.Observability) *Handler {
	return &Handler{discord: discord, observability: options}
}

func NewDefaultHandler(cfg config.Config) (*Handler, error) {
	webhookURL, err := cfg.AlarmNotifier.RequireDiscordWebhookURL()
	if err != nil {
		return nil, err
	}
	httpClient := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return NewHandler(NewDiscordClient(httpClient, webhookURL), cfg.Observability), nil
}

func (h *Handler) Handle(ctx context.Context, event events.SNSEvent) error {
	var errs []error
	for _, record := range event.Records {
		fields := map[string]any{"sns_message_id": record.SNS.MessageID}
		alarm, err := parseAlarmMessage(record.SNS.Message)
		if err != nil {
			observability.LogError(ctx, "alarm.parse_failed", err, h.observability, fields)
			errs = append(errs, err)
			continue
		}
		fields["alarm_name"] = alarm.AlarmName
		fields["alarm_state"] = alarm.NewStateValue
		observability.LogInfo(ctx, "alarm.received", h.observability, fields)

		if err := h.discord.SendAlarm(ctx, alarm, h.observability.EnvironmentName); err != nil {
			observability.LogError(ctx, "alarm.notify_failed", err, h.observability, fields)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func parseAlarmMessage(message string) (Alarm, error) {
	if strings.TrimSpace(message) == "" {
		return Alarm{}, errors.New("SNS record has no message")
	}

	var alarm Alarm
	if err := json.Unmarshal([]byte(message), &alarm); err != nil {
		return Alarm{}, fmt.Errorf("decode CloudWatch alarm message: %w", err)
	}
	if alarm.AlarmName == "" {
		return Alarm{}, errors.New("CloudWatch alarm message missing required field AlarmName")
	}
	return alarm, nil
}
