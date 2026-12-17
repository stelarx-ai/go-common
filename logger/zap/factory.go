package zap

import (
	"github.com/aomi-go/common/logger"
	"go.uber.org/zap"
)

func NewZapLoggerCreator(cfg zap.Config, options ...zap.Option) (logger.Creator, error) {
	newOptions := []zap.Option{
		zap.AddCallerSkip(2),
	}

	newOptions = append(newOptions, options...)

	provider, err := cfg.Build(newOptions...)
	if nil != err {
		return nil, err
	}

	return func(name string) logger.Logger {
		// Log uses value receivers, so each field chain starts from this empty entry.
		return Log{provider: provider.Named(name)}
	}, nil
}
