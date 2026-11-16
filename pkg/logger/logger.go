package logger

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type level int

const (
	levelOff level = iota
	levelError
	levelInfo
	levelDebug
)

type logPattern struct {
	Timestamp  string `json:"timestamp"`
	Level      string `json:"level"`
	Detail     string `json:"detail"`
	Exceptions string `json:"exceptions,omitempty"`
	Metadata   []any  `json:"metadata,omitempty"`
}

var output io.Writer = os.Stderr

var outputMutex sync.Mutex

func Error(ctx context.Context, err error, message string, metadata ...any) {
	exception := ""
	if err != nil {
		exception = err.Error()
	}
	write(ctx, levelError, "ERROR", message, exception, metadata)
}

func Info(ctx context.Context, message string, metadata ...any) {
	write(ctx, levelInfo, "INFO", message, "", metadata)
}

func Debug(ctx context.Context, message string, metadata ...any) {
	write(ctx, levelDebug, "DEBUG", message, "", metadata)
}

func write(_ context.Context, messageLevel level, levelName, message, exception string, metadata []any) {
	if configuredLevel() < messageLevel {
		return
	}
	encoded, err := json.Marshal(logPattern{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Level:      levelName,
		Detail:     message,
		Exceptions: exception,
		Metadata:   metadata,
	})
	if err != nil {
		return
	}
	outputMutex.Lock()
	defer outputMutex.Unlock()
	_, _ = output.Write(append(encoded, '\n'))
}

func configuredLevel() level {
	switch strings.ToUpper(os.Getenv("LOG_LEVEL")) {
	case "ERROR":
		return levelError
	case "INFO":
		return levelInfo
	case "DEBUG", "TRACE":
		return levelDebug
	default:
		return levelOff
	}
}
