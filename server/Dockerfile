FROM golang:1.21-bookworm as builder

WORKDIR /app

# ホットリロードツール
RUN go install github.com/cosmtrek/air@v1.27.3

CMD ["/app/start.sh"]
