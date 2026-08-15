# benzhi.Dockerfile - File Renamer 项目评测镜像
# 基于 golang:1.22 官方镜像，容器内保留完整 Go 工具链

FROM golang:1.22

WORKDIR /app

# 复制 go.mod 和源代码
COPY go.mod ./
COPY . .

# 预先下载依赖并编译验证
RUN go mod download
RUN go build ./...

# 暴露端口
EXPOSE 8080

# 设置环境变量
ENV GIN_MODE=release
ENV SERVER_HOST=0.0.0.0
ENV SERVER_PORT=8080

# 默认启动命令
CMD ["go", "run", "./cmd/server"]
