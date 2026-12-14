package config

const UnknownConsumer = "unknown"

var validConsumers = map[string]bool{
	"lhowsam-dev":   true,
	"lhowsam-prod":  true,
	"lhowsam-local": true,
}

func NormaliseConsumer(consumer string) string {
	switch {
	case consumer == "":
		return ""
	case validConsumers[consumer]:
		return consumer
	default:
		return UnknownConsumer
	}
}
