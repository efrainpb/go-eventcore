package logger

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"go.uber.org/zap"
)

type ZapLogger struct {
	app   string
	sugar *zap.SugaredLogger
}

func (z ZapLogger) Info(msg string, keysAndValues ...interface{}) {
	z.sugar.Infow(msg, "data", keysAndValues, "app", z.app)
}

func (z ZapLogger) Error(msg string, keysAndValues ...interface{}) {
	z.sugar.Errorw(msg, "data", keysAndValues, "app", z.app)
}

func (z ZapLogger) Warn(msg string, keysAndValues ...interface{}) {
	z.sugar.Warnw(msg, "data", keysAndValues, "app", z.app)
}

func (z ZapLogger) Debug(msg string, keysAndValues ...interface{}) {
	z.sugar.Debugw(msg, "data", keysAndValues, "app", z.app)
}

func New(app string) logcontract.Logger {
	ctx := zap.AddCallerSkip(1)

	logger, _ := zap.NewProduction(ctx)
	sugar := logger.Sugar()
	return ZapLogger{app: app, sugar: sugar}
}
