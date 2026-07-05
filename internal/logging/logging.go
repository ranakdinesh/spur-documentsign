package logging

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

func Ensure(log *zerolog.Logger) *zerolog.Logger {
	if log != nil {
		return log
	}
	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()
	return &logger
}

func Component(log *zerolog.Logger, component string) *zerolog.Logger {
	base := Ensure(log)
	logger := base.With().Str("component", component).Logger()
	return &logger
}

func Discard() *zerolog.Logger {
	logger := zerolog.New(io.Discard)
	return &logger
}
