package middleware

import (
	"context"
	"fmt"

	"go-graphql/internal/logger"

	"github.com/99designs/gqlgen/graphql"
)

// リクエスト単位のログ出力用のAroundResponses
func LoggingAroundResponses(logger logger.Logger) func(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
	return func(ctx context.Context, next graphql.ResponseHandler) *graphql.Response {
		// リクエストのクエリ関連情報を取得
		opCtx := graphql.GetOperationContext(ctx)

		// リクエストの開始ログ
		msg := fmt.Sprintf("go-graphql request start [Operation=%s, Query=%s, Variables=%s]", opCtx.OperationName, opCtx.RawQuery, opCtx.Variables)
		logger.Info(false, ctx, msg)

		resp := next(ctx)

		// リクエストの完了ログ
		msg = "go-graphql request finished"
		logger.Info(false, ctx, msg)

		return resp
	}
}
