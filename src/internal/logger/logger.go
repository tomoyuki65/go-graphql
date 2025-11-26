package logger

import (
	"context"
	"log/slog"
	"os"
	"runtime"
)

// カスタムロガー用のハンドラー設定
type SlogHandler struct {
	slog.Handler
}

func (h *SlogHandler) Handle(ctx context.Context, r slog.Record) error {
	// rをコピー
	newRecord := r.Clone()

	// runtimeからプログラムカウンターを取得して上書き
	pc, _, _, ok := runtime.Caller(4)
	if ok {
		newRecord.PC = pc
	}

	// コンテキストに設定した値からAddAttrsを追加
	requestID, ok := ctx.Value("requestID").(string)
	if ok {
		newRecord.AddAttrs(slog.Attr{Key: "requestID", Value: slog.String("requestID", requestID).Value})
	}

	return h.Handler.Handle(ctx, newRecord)
}

var slogHandler = &SlogHandler{
	slog.NewJSONHandler(os.Stdout, nil),
}

var slogHandlerAddSource = &SlogHandler{
	slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}),
}

// slogの定義
var logger = slog.New(slogHandler)
var loggerAddSource = slog.New(slogHandlerAddSource)

// カスタムロガー用のインターフェース設定
type Logger interface {
	Info(addSource bool, ctx context.Context, message string)
	Warn(addSource bool, ctx context.Context, message string)
	Error(addSource bool, ctx context.Context, message string)
}

// カスタムロガーの定義
type customLogger struct{}

func NewLogger() Logger {
	return &customLogger{}
}

func (cl *customLogger) Info(addSource bool, ctx context.Context, message string) {
	if addSource {
		loggerAddSource.InfoContext(ctx, message)
	} else {
		logger.InfoContext(ctx, message)
	}
}

func (cl *customLogger) Warn(addSource bool, ctx context.Context, message string) {
	if addSource {
		loggerAddSource.WarnContext(ctx, message)
	} else {
		logger.WarnContext(ctx, message)
	}
}

func (cl *customLogger) Error(addSource bool, ctx context.Context, message string) {
	if addSource {
		loggerAddSource.ErrorContext(ctx, message)
	} else {
		logger.ErrorContext(ctx, message)
	}
}
