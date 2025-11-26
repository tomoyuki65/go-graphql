package user

import (
	"context"
	"net/http"
	"time"

	model "go-graphql/internal/domain/user"
)

type userHttpClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewUserHttpClient(httpClient *http.Client, baseURL string) UserClient {
	return &userHttpClient{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (c *userHttpClient) FindByUID(_ctx context.Context, uid string) (*model.User, error) {
	// データを返す例（実際にはc.httpClientを使って外部APIを実行する想定）
	var user *model.User

	if uid == "xxxx-xxxx-xxxx-0001" {
		user = &model.User{
			ID:        1,
			UID:       "xxxx-xxxx-xxxx-0001",
			LastName:  "田中",
			FirstName: "太郎",
			Email:     "t.tanaka@example.com",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: nil,
		}
	} else {
		// 空のオブジェクトが帰ってきた場合を想定
		user = &model.User{
			ID:        0,
			UID:       "",
			LastName:  "",
			FirstName: "",
			Email:     "",
			CreatedAt: time.Time{},
			UpdatedAt: time.Time{},
			DeletedAt: nil,
		}
	}

	// データ存在チェック
	if user.UID == "" {
		// データが存在しない場合はnilを返す
		return nil, nil
	}

	return user, nil
}
