package logger

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// Interface -.
type Interface interface {
	Debug(message string, args ...any)
	Info(message string, args ...any)
	Warn(message string, args ...any)
	Error(message string, args ...any)
	Fatal(message string, args ...any)
}

type Logger struct {
	logger *logrus.Entry
}

var _ Interface = (*Logger)(nil) // compile-time check that Logger implements Interface

func New(level string) *Logger {
	var l logrus.Level

	switch strings.ToLower(level) {
	case "error":
		l = logrus.ErrorLevel
	case "warn":
		l = logrus.WarnLevel
	case "info":
		l = logrus.InfoLevel
	case "debug":
		l = logrus.DebugLevel
	default:
		l = logrus.InfoLevel
	}

	logger := logrus.NewEntry(logrus.StandardLogger())
	logger.Logger.SetLevel(l)

	return &Logger{logger: logger}
}

func (l *Logger) Info(message string, args ...any) {
	l.logger.Infof(message, args...)
}

func (l *Logger) Debug(message string, args ...any) {
	l.logger.Debugf(message, args...)
}

func (l *Logger) Warn(message string, args ...any) {
	l.logger.Warnf(message, args...)
}

func (l *Logger) Error(message string, args ...any) {
	l.logger.Errorf(message, args...)
}

func (l *Logger) Fatal(message string, args ...any) {
	l.logger.Fatalf(message, args...)
	os.Exit(1)
}
