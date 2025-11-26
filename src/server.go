package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"go-graphql/graph"
	graphMW "go-graphql/graph/middleware"
	"go-graphql/internal/logger"
	httpMW "go-graphql/internal/middleware"
	// クライアント層
	clientUser "go-graphql/internal/client/user"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultPort = "8080"

func main() {
	/**********************
	* .env ファイルの読み込み
	***********************/
	err := godotenv.Load()
	if err != nil {
		slog.Error(".envファイルの読み込みに失敗しました。")
	}

	// ENV
	env := os.Getenv("ENV")

	// ポート番号
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	/***************
	* ロガー設定
	****************/
	logger := logger.NewLogger()

	/****************************
	* クライアント層のインスタンス化
	*****************************/
	// httpClientの設定
	httpClient := &http.Client{}

	// userクライアントの設定
	userBaseURL := os.Getenv("USER_BASE_URL")
	userClient := clientUser.NewUserHttpClient(httpClient, userBaseURL)

	/****************
	* GraphQL用の設定
	*****************/
	// ハンドラー設定
	srv := handler.New(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			// インスタンス設定の追加
			Logger:     logger,
			UserClient: userClient,
		},
	}))

	// ミドルウェア設定
	srv.AroundResponses(graphMW.LoggingAroundResponses(logger))

	// その他
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	/***************
	* CORS設定
	****************/
	allowedOriginURL := os.Getenv("ALLOWED_ORIGIN_URL")
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{allowedOriginURL},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
	})

	/*********************
	* http用のハンドラー設定
	**********************/
	// 本番環境以外の場合はPlaygroundを設定
	if env != "production" {
		http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	}
	finalHandler := c.Handler(httpMW.Request(srv))
	http.Handle("/query", finalHandler)

	/*********************
	* サーバー起動
	**********************/
	slog.Info(fmt.Sprintf("[ENV=%s] Start go-graphql Server Port: %s", env, port))
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
