package logging

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	tsKey         = "timestamp"
	ErrParseLevel = "error ParseAtomicLevel"
	ErrBuild      = "error logConfig.Build"
)

func NewLogger(level, encoding, output, messageKey string) (*zap.SugaredLogger, error) {
	logLevel, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return nil, fmt.Errorf("%s %s %w", ErrParseLevel, level, err)
	}

	logger, err := zap.Config{
		Level:       logLevel,
		Encoding:    encoding,
		OutputPaths: []string{output},
		EncoderConfig: zapcore.EncoderConfig{
			MessageKey: messageKey,
			TimeKey:    tsKey,
			EncodeTime: zapcore.RFC3339NanoTimeEncoder,
		},
		DisableStacktrace: true,
	}.Build()

	if err != nil {
		return nil, fmt.Errorf("%s %w", ErrBuild, err)
	}

	return logger.Sugar(), nil
}
