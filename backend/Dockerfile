# バージョンを固定せず、最新のGo（alpine版）を使用する
FROM golang:alpine

RUN apk update && apk add git

WORKDIR /app

# airの新しい公式リポジトリからインストール
RUN go install github.com/air-verse/air@latest

# 初期化前なので、まずはソースコードのみをコピーする設定にしておく
COPY . .