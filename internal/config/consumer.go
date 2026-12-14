package config

import "strings"

const UnknownConsumer = "unknown"

var validConsumers = map[string]bool{
	"lhowsam-dev":   true,
	"lhowsam-prod":  true,
	"lhowsam-local": true,
}

func ConsumerFromHeaders(headers map[string]string) string {
	consumer := HeaderValue(headers, "x-consumer")
	switch {
	case consumer == "":
		return ""
	case validConsumers[consumer]:
		return consumer
	default:
		return UnknownConsumer
	}
}

func HeaderValue(headers map[string]string, key string) string {
	for headerKey, value := range headers {
		if strings.EqualFold(headerKey, key) {
			return value
		}
	}
	return ""
}
