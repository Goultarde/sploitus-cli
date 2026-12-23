package main

import (
	"fmt"
	"os"
)

// useColor is off when stdout is piped/redirected or NO_COLOR is set (https://no-color.org).
var useColor = func() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}()

func style(code, s string) string {
	if !useColor {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func bold(s string) string  { return style("1", s) }
func dim(s string) string   { return style("2", s) }
func cyan(s string) string  { return style("1;36", s) }
func green(s string) string { return style("32", s) }

// scoreColor colors a CVSS-like score: red >= 9, yellow >= 7, green otherwise.
func scoreColor(score float64) string {
	s := fmt.Sprintf("%.1f", score)
	switch {
	case score >= 9:
		return style("1;31", s)
	case score >= 7:
		return style("1;33", s)
	default:
		return style("32", s)
	}
}

func link(url string) string { return style("4;34", url) }
