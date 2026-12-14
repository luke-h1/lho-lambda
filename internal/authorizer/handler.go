package authorizer

import (
	"context"
	"crypto/subtle"

	"github.com/aws/aws-lambda-go/events"
	"github.com/luke-h1/lho-lambda/internal/config"
	"github.com/luke-h1/lho-lambda/internal/observability"
)

type Handler struct {
	apiKey        string
	observability config.Observability
}

func NewHandler(cfg config.Config) (*Handler, error) {
	apiKey, err := cfg.Authorizer.RequireAPIKey()
	if err != nil {
		return nil, err
	}
	return &Handler{apiKey: apiKey, observability: cfg.Observability}, nil
}

func (h *Handler) Handle(ctx context.Context, request events.APIGatewayV2CustomAuthorizerV2Request) (events.APIGatewayV2CustomAuthorizerSimpleResponse, error) {
	consumer := config.ConsumerFromHeaders(request.Headers)
	_, invocation := observability.Begin(ctx, observability.Descriptor{
		Operation: "authorizer",
		Route:     request.RouteKey,
		Method:    request.RequestContext.HTTP.Method,
		Consumer:  consumer,
	}, h.observability)

	reason := h.decide(config.HeaderValue(request.Headers, "x-api-key"), consumer)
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
	if subtle.ConstantTimeCompare([]byte(apiKey), []byte(h.apiKey)) != 1 {
		return "invalid_api_key"
	}
	if consumer == config.UnknownConsumer {
		return "invalid_consumer"
	}
	return "allowed"
}
