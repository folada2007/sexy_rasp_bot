package logrus

import (
	"os"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo"
	"github.com/sirupsen/logrus"
)

type Logger struct{
	logger *logrus.Logger
}

type Config struct {
    Level  string
    Output *os.File
    Format string
    Caller bool
    Colors bool
}

func NewLogger(cfg *Config) *Logger {
	logger := logrus.New()

	lvl, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	logger.SetLevel(lvl)

	if cfg.Output != nil {
		logger.SetOutput(cfg.Output)
	}

	if cfg.Format == "json" {
        logger.SetFormatter(&logrus.JSONFormatter{})
    } else {
        logger.SetFormatter(&logrus.TextFormatter{
            FullTimestamp: true,
            ForceColors:   cfg.Colors,
        })
    }

	logger.SetReportCaller(cfg.Caller)

	  return &Logger{logger: logger}
}

func (l *Logger) Debug(msg string, fields ...repo.Field) {
    l.logger.WithFields(toLogrusFields(fields)).Debug(msg)
}

func (l *Logger) Info(msg string, fields ...repo.Field) {
    l.logger.WithFields(toLogrusFields(fields)).Info(msg)
}

func (l *Logger) Warn(msg string, fields ...repo.Field) {
    l.logger.WithFields(toLogrusFields(fields)).Warn(msg)
}

func (l *Logger) Error(msg string, fields ...repo.Field) {
    l.logger.WithFields(toLogrusFields(fields)).Error(msg)
}

func toLogrusFields(fields []repo.Field) logrus.Fields {
    result := make(logrus.Fields)
    for _, field := range fields {
        result[field.Key] = field.Value
    }
    return result
}