# ==========================================
# 阶段一：Go 核心后端编译 (Go 1.23 Alpine)
# ==========================================
FROM golang:1.23-alpine@sha256:383395b794dffa5b53012a212365d40c8e37109a626ca30d6151c8348d380b5f AS server-builder
WORKDIR /app/server

# 配置国内阿里云 apk 源极速安装 git 工具
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache git

# 配置国内 Go 代理与工具链自动升级
ENV GOPROXY=https://goproxy.cn,direct
ENV GOTOOLCHAIN=auto
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY apps/server/ ./

# 自动解析依赖并生成 go.sum
RUN go mod tidy

# 编译极简静态二进制
RUN go build -ldflags="-s -w" -o /app/idc-console ./cmd/server

# ==========================================
# 阶段二：生产超轻量运行镜像 (仅约 20MB)
# ==========================================
FROM alpine:3.20@sha256:d9e853e87e55526f6b2917df91a2115c36dd7c696a35be12163d44e6e2a4b6bc
WORKDIR /app

# 配置国内源极速安装时区与证书
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

COPY --from=server-builder /app/idc-console /app/idc-console

EXPOSE 1314

ENV APP_MODE=mock
ENV PORT=1314

ENTRYPOINT ["/app/idc-console"]
