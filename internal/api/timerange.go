package api

type timeRange string

const (
	shortTerm  timeRange = "short_term"
	mediumTerm timeRange = "medium_term"
	longTerm   timeRange = "long_term"
)

func parseTimeRange(value string) timeRange {
	switch parsed := timeRange(value); parsed {
	case shortTerm, mediumTerm, longTerm:
		return parsed

	default:
		return mediumTerm
	}
}
