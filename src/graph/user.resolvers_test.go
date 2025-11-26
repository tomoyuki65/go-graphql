package graph_test

import (
	"testing"
	"time"

	"go-graphql/graph"
	mockUserClient "go-graphql/internal/client/user/mock_user"
	domainUser "go-graphql/internal/domain/user"
	mockLogger "go-graphql/internal/logger/mock_logger"
	httpMW "go-graphql/internal/middleware"

	"github.com/99designs/gqlgen/client"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/stretchr/testify/assert"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/mock/gomock"
)

func TestResolversUser(t *testing.T) {
	/*********
	* モック化
	**********/
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// ロガーのモック化
	mockLogger := mockLogger.NewMockLogger(ctrl)

	// クライアント層のモック化
	mockUserClient := mockUserClient.NewMockUserClient(ctrl)

	/**************************
	* gqlgenのテスト用クライアント
	***************************/
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			Logger:     mockLogger,
			UserClient: mockUserClient,
		},
	}))
	handler := httpMW.Request(srv)
	c := client.New(handler)

	t.Run("正常終了すること", func(t *testing.T) {
		// ロガーのモック設定
		mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).Return()

		// ユーザークライアントのモック設定
		expectedUser := &domainUser.User{
			ID:        int64(1),
			UID:       "xxxx-xxxx-xxxx-0001",
			LastName:  "田中",
			FirstName: "太郎",
			Email:     "t.tanaka@example.com",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: nil,
		}
		mockUserClient.EXPECT().FindByUID(gomock.Any(), gomock.Any()).Return(expectedUser, nil)

		// レスポンス結果用の変数定義
		var res struct {
			User struct {
				ID        int64   `json:"id"`
				UID       string  `json:"uid"`
				LastName  string  `json:"last_name"`
				FirstName string  `json:"first_name"`
				Email     string  `json:"email"`
				CreatedAt string  `json:"created_at"`
				UpdatedAt string  `json:"updated_at"`
				DeletedAt *string `json:"deleted_at"`
			} `json:"user"`
		}

		// クエリの設定
		query := `
			query {
				user(uid: "xxxx-xxxx-xxxx-0001") {
					id
					uid
					last_name
					first_name
					email
					created_at
					updated_at
					deleted_at
				}
			}
		`

		// テストの実行
		err := c.Post(query, &res)

		// 検証
		assert.NoError(t, err)
		assert.Equal(t, int64(1), res.User.ID)
		assert.Equal(t, "xxxx-xxxx-xxxx-0001", res.User.UID)
		assert.Equal(t, "田中", res.User.LastName)
		assert.Equal(t, "太郎", res.User.FirstName)
		assert.Equal(t, "t.tanaka@example.com", res.User.Email)
		assert.NotNil(t, res.User.CreatedAt)
		assert.NotNil(t, res.User.UpdatedAt)
		assert.Nil(t, res.User.DeletedAt)
	})

	t.Run("uidのバリデーションエラー", func(t *testing.T) {
		// ロガーのモック設定
		mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).Return()
		mockLogger.EXPECT().Warn(gomock.Any(), gomock.Any(), gomock.Any()).Return()

		// レスポンス結果用の変数定義
		var res struct {
			User *struct {
				ID        int64   `json:"id"`
				UID       string  `json:"uid"`
				LastName  string  `json:"last_name"`
				FirstName string  `json:"first_name"`
				Email     string  `json:"email"`
				CreatedAt string  `json:"created_at"`
				UpdatedAt string  `json:"updated_at"`
				DeletedAt *string `json:"deleted_at"`
			} `json:"user"`
		}

		// クエリの設定
		query := `
			query {
				user(uid: "xxxx-xxxx-xxxx-0001-x") {
					id
					uid
					last_name
					first_name
					email
					created_at
					updated_at
					deleted_at
				}
			}
		`

		// テストの実行
		err := c.Post(query, &res)

		// 検証
		assert.Error(t, err)
		assert.Nil(t, res.User)
		assert.Contains(t, err.Error(), "uid is too long")

		if errList, ok := err.(gqlerror.List); ok {
			assert.Equal(t, 1, len(errList))
			assert.Equal(t, "uid is too long [Object=Query, FieldName=user, Alias=user]", errList[0].Message)
			assert.Equal(t, "user", errList[0].Path)
		}
	})
}
