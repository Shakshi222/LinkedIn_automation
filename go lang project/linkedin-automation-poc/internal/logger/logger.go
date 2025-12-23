package logger

import "go.uber.org/zap"

func New() *zap.SugaredLogger {
	log, _ := zap.NewProduction()
	return log.Sugar()
}
