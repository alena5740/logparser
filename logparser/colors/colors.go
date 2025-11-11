package colors

import (
	"github.com/fatih/color"
)

func Colorize(level string) string {
	switch level {
	case "fatal", "error":
		return color.New(color.FgRed).Sprint(level)
	case "warn", "warning":
		return color.New(color.FgYellow).Sprint(level)
	case "info":
		return color.New(color.FgGreen).Sprint(level)
	case "debug":
		return color.New(color.FgCyan).Sprint(level)
	case "trace":
		return color.New(color.FgWhite).Sprint(level)
	default:
		return color.New(color.FgHiBlack).Sprint(level)
	}
}
