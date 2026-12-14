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
	discord       *discordClient
	observability config.Observability
}

func NewHandler(cfg config.Config) (*Handler, error) {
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
	return &Handler{discord: newDiscordClient(httpClient, webhookURL), observability: cfg.Observability}, nil
}

func (h *Handler) Handle(ctx context.Context, event events.SNSEvent) error {
	ctx, invocation := observability.Begin(ctx, observability.Descriptor{
		Operation: "alarm-notifier",
		Route:     "sns",
		Method:    "SNS",
	}, h.observability)

	err := h.notify(ctx, event)
	if err != nil {
		invocation.RecordFailure(err)
		invocation.Complete(http.StatusInternalServerError, "")
		return err
	}
	invocation.Complete(http.StatusOK, "")
	return nil
}

func (h *Handler) notify(ctx context.Context, event events.SNSEvent) error {
	if len(event.Records) == 0 {
		return errors.New("SNS event has no records")
	}

	var errs []error
	for _, record := range event.Records {
		alarm, err := parseAlarmMessage(record.SNS.Message)
		if err != nil {
			errs = append(errs, fmt.Errorf("SNS message %s: %w", record.SNS.MessageID, err))
			continue
		}
		observability.LogInfo(ctx, "alarm.received", h.observability, map[string]any{
			"sns_message_id": record.SNS.MessageID,
			"alarm_name":     alarm.AlarmName,
			"alarm_state":    alarm.NewStateValue,
		})

		if err := h.discord.SendAlarm(ctx, alarm, h.observability.EnvironmentName); err != nil {
			errs = append(errs, fmt.Errorf("SNS message %s: notify alarm %s: %w", record.SNS.MessageID, alarm.AlarmName, err))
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
