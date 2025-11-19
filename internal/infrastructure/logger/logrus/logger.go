package logrus

import (
	"os"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/sirupsen/logrus"
)

type LoggerFormat string

const (
	Text LoggerFormat = "text"
	Json LoggerFormat = "json"
)

type LogrusLogger struct {
	logger *logrus.Logger
}

type Config struct {
	Level  string
	Output *os.File
	Format LoggerFormat
	Caller bool
	Colors bool
}

func NewLogrusLogger(cfg *Config) *LogrusLogger {
	logger := logrus.New()

	lvl, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	logger.SetLevel(lvl)

	if cfg.Output != nil {
		logger.SetOutput(cfg.Output)
	}

	if cfg.Format == Json {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
			ForceColors:   cfg.Colors,
		})
	}

	logger.SetReportCaller(cfg.Caller)

	return &LogrusLogger{logger: logger}
}

func (l *LogrusLogger) Debug(msg string, fields ...logger.Field) {
	field := l.merge(fields...)
	l.logger.WithFields(logrus.Fields(field)).Debug(msg)
}

func (l *LogrusLogger) Info(msg string, fields ...logger.Field) {
	field := l.merge(fields...)
	l.logger.WithFields(logrus.Fields(field)).Info(msg)
}

func (l *LogrusLogger) Warn(msg string, fields ...logger.Field) {
	field := l.merge(fields...)
	l.logger.WithFields(logrus.Fields(field)).Warn(msg)
}

func (l *LogrusLogger) Error(msg string, fields ...logger.Field) {
	field := l.merge(fields...)
	l.logger.WithFields(logrus.Fields(field)).Error(msg)
}

func (l *LogrusLogger) F(key string, value interface{}) logger.Field {
	return logger.Field{key: value}
}

func (l *LogrusLogger) merge(fields ...logger.Field) logger.Field {
	var field = logger.Field{}

	for _, f := range fields {
		for k, v := range f {
			field[k] = v
		}
	}

	return field
}
