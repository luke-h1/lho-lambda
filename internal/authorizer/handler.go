package authorizer

import (
	"context"
	"crypto/subtle"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/observability"
)

type Handler struct {
	apiKey        string
	observability config.Observability
}

func NewHandler(apiKey string, options config.Observability) *Handler {
	return &Handler{apiKey: apiKey, observability: options}
}

func NewDefaultHandler(cfg config.Config) (*Handler, error) {
	apiKey, err := cfg.Authorizer.RequireAPIKey()
	if err != nil {
		return nil, err
	}
	return NewHandler(apiKey, cfg.Observability), nil
}

func (h *Handler) Handle(ctx context.Context, request events.APIGatewayV2CustomAuthorizerV2Request) (events.APIGatewayV2CustomAuthorizerSimpleResponse, error) {
	consumer := config.NormaliseConsumer(headerValue(request.Headers, "x-consumer"))
	_, invocation := observability.Begin(ctx, observability.Descriptor{
		Operation: "authorizer",
		Route:     request.RouteKey,
		Method:    request.RequestContext.HTTP.Method,
		Consumer:  consumer,
	}, h.observability)

	reason := h.decide(headerValue(request.Headers, "x-api-key"), consumer)
	invocation.SetTag(observability.TagReason, reason)

	authorized := reason == "allowed"
	if authorized {
		invocation.Complete(200, "success")
	} else {
		invocation.Complete(401, "denied")
	}

	return events.APIGatewayV2CustomAuthorizerSimpleResponse{IsAuthorized: authorized}, nil
}

func (h *Handler) decide(apiKey, consumer string) string {
	if !secureCompare(apiKey, h.apiKey) {
		return "invalid_api_key"
	}
	if consumer == config.UnknownConsumer {
		return "invalid_consumer"
	}
	return "allowed"
}

func secureCompare(first, second string) bool {
	if first == "" || second == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(first), []byte(second)) == 1
}

func headerValue(headers map[string]string, key string) string {
	for headerKey, value := range headers {
		if strings.EqualFold(headerKey, key) {
			return value
		}
	}
	return ""
}
