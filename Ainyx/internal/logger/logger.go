package logger

import "go.uber.org/zap"

func Init() *zap.Logger {
	log, _ := zap.NewProduction()
	return log
}
