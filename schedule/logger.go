package schedule

import (
	"context"
	"log/slog"
)

// Logger 记录调度事件及其结构化属性，实现须支持并发调用。
type Logger interface {
	Debug(msg string, attrs ...slog.Attr)
	Info(msg string, attrs ...slog.Attr)
	Error(msg string, attrs ...slog.Attr)
}

// AdaptSlog 将标准库日志器适配为 Logger。传入 nil 时使用当前的 slog.Default()。
func AdaptSlog(logger *slog.Logger) Logger {
	if logger == nil {
		logger = slog.Default()
	}
	return slogAdapter{logger: logger}
}

type slogAdapter struct {
	logger *slog.Logger
}

func (a slogAdapter) Debug(msg string, attrs ...slog.Attr) {
	a.logger.LogAttrs(context.Background(), slog.LevelDebug, msg, attrs...)
}

func (a slogAdapter) Info(msg string, attrs ...slog.Attr) {
	a.logger.LogAttrs(context.Background(), slog.LevelInfo, msg, attrs...)
}

func (a slogAdapter) Error(msg string, attrs ...slog.Attr) {
	a.logger.LogAttrs(context.Background(), slog.LevelError, msg, attrs...)
}
