# Go言語によるGraphQLのBFFサンプル
Go言語（Golang）でGraphQLのBFFを開発するサンプルです。  
  
<br />
  
## 要件
Go: 1.25.4  
gqlgen: v0.17.83  
air: v1.63.1  
staticcheck: latest  
mockgen: latest  
  
<br />
  
## ローカル開発環境構築
### 1. 環境変数ファイルをリネーム
```
cp ./src/.env.example ./src/.env
```  
  
### 2. コンテナのビルドと起動
```
docker compose build --no-cache
docker compose up -d
```  
  
### 3. コンテナの停止・削除
```
docker compose down
```  
  
<br />
  
## GraphQL APIの作成手順  
  1. スキーマ定義  
    スキーマファイル（src/graph/xxx.graphqls）を追加・更新する。  
  
  2. ファイル生成・更新  
    コマンド「docker compose run --rm graphql gqlgen generate」を実行し、スキーマファイルから各種ファイルの生成・更新をします。  
  
  3. ドメイン定義やクライアント層の追加  
    必要に応じて外部API実行用のドメイン定義（src/internal/domain/）やクライアント層（src/internal/client/）の各種ファイルを追加・更新します。  
  
  4. 共通リゾルバーファイル更新  
    必要に応じて共通リゾルバーファイル（src/graph/resolver.go）のResolver構造体にクライアント層のインターフェース定義を追加します。  
  
  5. ドメイン用リゾルバーファイル更新  
    スキーマ定義により自動生成したリゾルバーファイル（src/graph/xxx.resolvers.go）の関数に具体的な処理を記述します。  
  
  6. mainファイル（src/server.go）の修正  
    共通リゾルバーファイルを更新した場合は、mainファイル（src/server.go）のGraphQL用ハンドラー設定にクライアント層のインスタンスを追加するよう修正します。  
    

<br />
  
## コード修正後に使うコマンド
ローカルサーバー起動中に以下のコマンドを実行可能です。  
  
### 1. go.modの修正
```
docker compose exec graphql go mod tidy
```  
  
### 2. フォーマット修正
```
docker compose exec graphql go fmt ./...
```  
  
### 3. コード解析チェック
```
docker compose exec graphql sh -c "staticcheck ./graph/... 2>&1 | grep -v 'ec.Errorf is deprecated'"
```  
> ※staticcheckによる静的コード解析では自動生成されるファイル「src/graph/generated.go」も対象になってしまって警告が出るため、それを除外するようなコマンドにしています。  
  
### 4. モック用ファイル作成（例）  
・クライアント層のモックファイル作成
```
docker compose exec graphql mockgen -source=./internal/client/XXX/XXX.go -destination=./internal/client/XXX/mock_XXX/mock_XXX.go
```  
  
### 5. テストコードの実行
・テストコードのファイル（ _test.go ）を追加したパッケージのみテストを実行
```
docker compose exec graphql go test -v $(docker compose exec graphql go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./...)
```  
  
<br />
  
## 本番環境用のコンテナについて
本番環境用コンテナをローカルでビルドして確認したい場合は、以下の手順で行って下さい。  
  
### 1. .env.productionの注意事項
本番環境用の環境変数ファイルとして「.env.production」を使っていますが、このファイルには機密情報を含めないようにご注意下さい。（機密情報は各種インフラにあるシークレットサービスを利用する。）  
  
### 2. コンテナのビルド
以下のコマンドを実行し、コンテナをビルドします。  
```
docker build --no-cache -f ./deploy/docker/prod/Dockerfile -t go-graphql:v1.0.0 .
```  
> ※本番環境用を想定してタグでバージョン「1.0.0」を設定
  
> ※CI/CDなどでデプロイする場合は、Gitのコミットのハッシュ値などをタグとして利用します。
  
### 3. コンテナの起動
以下のコマンドを実行し、コンテナを起動します。  
```
docker run -d -p 80:8080 go-graphql:v1.0.0
```  
  
<br />
  
## 参考記事  
[・Go言語（Golang）でGraphQLのBFFを開発する方法まとめ](https://golang.tomoyuki65.com/how-to-develop-bff-with-graphql-in-golang)  
  