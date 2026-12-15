package cli

import (
	"fmt"
	"io"
	"os"
)

type logLevel int

const (
	levelDebug logLevel = iota
	levelInfo
	levelWarn
	levelError
)

// Logger writes level-tagged status/progress lines to stderr. Results (the generated
// file content, --json output) never go through the logger.
type Logger struct {
	Out      io.Writer
	minLevel logLevel
	color    bool
}

// SetMinLevel sets the lowest level that is printed.
func (l *Logger) SetMinLevel(level logLevel) {
	l.minLevel = level
}

// SetColor enables or disables ANSI colors.
func (l *Logger) SetColor(enabled bool) {
	l.color = enabled
}

// Debug logs at debug level.
func (l *Logger) Debug(format string, args ...any) {
	l.log(levelDebug, "DEBUG", format, args...)
}

// Info logs at info level.
func (l *Logger) Info(format string, args ...any) {
	l.log(levelInfo, "INFO", format, args...)
}

// Success logs a successful operation at info level.
func (l *Logger) Success(format string, args ...any) {
	l.log(levelInfo, "SUCCESS", format, args...)
}

// Warn logs at warning level.
func (l *Logger) Warn(format string, args ...any) {
	l.log(levelWarn, "WARN", format, args...)
}

// Error logs at error level.
func (l *Logger) Error(format string, args ...any) {
	l.log(levelError, "ERROR", format, args...)
}

func (l *Logger) log(level logLevel, label, format string, args ...any) {
	if level < l.minLevel {
		return
	}
	message := fmt.Sprintf(format, args...)
	if l.color {
		fmt.Fprintf(l.Out, "%s[%s]%s %s\n", ansiColor(label), label, ansiReset, message)
		return
	}
	fmt.Fprintf(l.Out, "[%s] %s\n", label, message)
}

const ansiReset = "\x1b[0m"

func ansiColor(label string) string {
	switch label {
	case "ERROR":
		return "\x1b[31;1m"
	case "WARN":
		return "\x1b[33m"
	case "SUCCESS":
		return "\x1b[32m"
	case "DEBUG":
		return "\x1b[2m"
	default:
		return "\x1b[34m"
	}
}

// colorEnabled reports whether ANSI colors should be used for w.
func colorEnabled(w io.Writer, noColor bool) bool {
	if noColor || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
