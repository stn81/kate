package cmd

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// initLogger 返回写 stderr 的结构化 logger。
//
// 批处理 CLI 跑完即退：不落分级轮转日志文件（那是常驻服务的关注点，需要 log_dir /
// 日志采样 / 外部收集）。stdout 留给数据产物，便于管道与重定向；日志一律走 stderr。
func initLogger() *zap.Logger {
	enc := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	core := zapcore.NewCore(enc, zapcore.Lock(os.Stderr), zapcore.InfoLevel)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	zap.ReplaceGlobals(logger)
	return logger
}
