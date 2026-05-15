package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// 全局日志变量（任何地方直接调用）
var (
	logger *zap.Logger
	Sugar  *zap.SugaredLogger // 简易版，支持 printf 风格
)

// InitZapLogger 初始化（main 里调用一次）
func InitZapLogger() {
	// 配置
	config := zap.NewProductionConfig()
	// 输出格式：console 更易读
	config.Encoding = "console"
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // 彩色日志

	// 构建 logger
	var err error
	logger, err = config.Build()
	if err != nil {
		panic("初始化日志失败: " + err.Error())
	}

	// 生成 sugar 日志（最常用）
	Sugar = logger.Sugar()

	// 程序退出时刷新缓冲区
	defer logger.Sync()
}

// 下面是对外简化方法，随便用
func Info(args ...interface{}) {
	Sugar.Info(args...)
}

func Infof(template string, args ...interface{}) {
	Sugar.Infof(template, args...)
}

func Error(args ...interface{}) {
	Sugar.Error(args...)
}

func Errorf(template string, args ...interface{}) {
	Sugar.Errorf(template, args...)
}

func Fatal(args ...interface{}) {
	Sugar.Fatal(args...)
}

func Warn(args ...interface{}) {
	Sugar.Warn(args...)
}
