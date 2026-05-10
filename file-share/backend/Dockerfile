# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 添加这一行：配置 Go 模块代理为国内镜像
ENV GOPROXY=https://goproxy.cn,https://goproxy.io,direct

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/main .

RUN mkdir -p /app/uploads

EXPOSE 8080

CMD ["./main"]
