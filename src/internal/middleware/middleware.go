package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// リクエスト単位用のミドルウェア
func Request(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// リクエスト単位で一意のIDを設定
		uuid := uuid.New().String()

		// コンテキストにrequestIDを追加
		ctx := context.WithValue(r.Context(), "requestID", uuid)

		// 処理実行
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
