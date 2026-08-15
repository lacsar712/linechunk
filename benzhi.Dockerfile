# 官方 Go 镜像，自带完整工具链
FROM golang:1.22

WORKDIR /app

# 无外部依赖 / 无 go.sum：直接复制源码
COPY . .

# 预编译一次，把编译缓存留在镜像里
RUN go build ./...

CMD ["bash"]
