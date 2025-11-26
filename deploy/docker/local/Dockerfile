FROM golang:1.25.4-alpine3.21

# タイムゾーン設定
ENV TZ=Asia/Tokyo

WORKDIR /go/src

COPY ./src .

# go.modがあれば依存関係をインストール
RUN if [ -f ./go.mod ]; then \
      go install; \
    fi

# gqlgenをインストール
RUN go install github.com/99designs/gqlgen@v0.17.83

# 開発用のライブラリをインストール
RUN go install github.com/air-verse/air@v1.63.1
RUN go install honnef.co/go/tools/cmd/staticcheck@latest
RUN go install go.uber.org/mock/mockgen@latest

EXPOSE 8080