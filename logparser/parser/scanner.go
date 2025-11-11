package parser

import "strings"

func DetectLogLevel(log string) string {
	logWords := strings.Fields(log)

	for _, logWord := range logWords {
		switch strings.ToUpper(logWord) {
		case "FATAL":
			return "fatal"
		case "ERROR":
			return "error"
		case "WARN":
			return "warn"
		case "WARNING":
			return "warning"
		case "INFO":
			return "info"
		case "DEBUG":
			return "debug"
		case "TRACE":
			return "trace"
		}
	}
	return "unknown"
}
