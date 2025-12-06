package util

import (
	"os"

	"github.com/rs/zerolog"
)

func NewLogger() *zerolog.Logger {
	logger := zerolog.New(os.Stdout).Level(zerolog.DebugLevel).
		With().
		Timestamp().
		Str("service", "go-ai-doc").
		Logger()

	return &logger
}
