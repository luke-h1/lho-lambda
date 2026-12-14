package api

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/aws/aws-lambda-go/events"
)

var defaultHeaders = map[string]string{
	"content-type": "application/json",
}

func jsonResponse(body any, revalidateSeconds int) (events.APIGatewayV2HTTPResponse, error) {
	cacheControl := "no-cache"
	if revalidateSeconds > 0 {
		cacheControl = fmt.Sprintf(
			"max-age=%[1]d, s-maxage=%[1]d, stale-while-revalidate=%[1]d, stale-if-error=%[1]d",
			revalidateSeconds)
	}
	return respond(200, body, cacheControl)
}

func errorResponse(statusCode int, message string) events.APIGatewayV2HTTPResponse {
	response, _ := respond(statusCode, ErrorResponse{Error: message}, "")
	return response
}

func respond(statusCode int, body any, cacheControl string) (events.APIGatewayV2HTTPResponse, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, err
	}

	headers := maps.Clone(defaultHeaders)
	if cacheControl != "" {
		headers["Cache-Control"] = cacheControl
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers:    headers,
		Body:       string(encoded),
	}, nil
}
