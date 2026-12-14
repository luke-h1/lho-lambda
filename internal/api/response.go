package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

func jsonResponse(body any, revalidateSeconds int) events.APIGatewayV2HTTPResponse {
	cacheControl := "no-cache"
	if revalidateSeconds > 0 {
		cacheControl = fmt.Sprintf(
			"max-age=%[1]d, s-maxage=%[1]d, stale-while-revalidate=%[1]d, stale-if-error=%[1]d",
			revalidateSeconds)
	}
	return respond(http.StatusOK, body, cacheControl)
}

func errorResponse(statusCode int, message string) events.APIGatewayV2HTTPResponse {
	return respond(statusCode, ErrorResponse{Error: message}, "")
}

func respond(statusCode int, body any, cacheControl string) events.APIGatewayV2HTTPResponse {
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(fmt.Sprintf("encode %T response: %v", body, err))
	}

	headers := map[string]string{"content-type": "application/json"}
	if cacheControl != "" {
		headers["Cache-Control"] = cacheControl
	}
	return events.APIGatewayV2HTTPResponse{StatusCode: statusCode, Headers: headers, Body: string(encoded)}
}
