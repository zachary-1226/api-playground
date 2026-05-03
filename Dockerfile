# 第一阶段：构建应用
FROM golang:1.22-alpine AS builder

# 全局设定工作目录为 /app
WORKDIR /app

# 安装构建可能需要的系统级依赖，如 git
RUN apk add --no-cache git

# 拷贝当前目录下的所有文件，包括隐藏文件
COPY . .

# 编译 Go 核心服务
RUN go build -o api-playground core_server.go

# 第二阶段：运行应用
FROM alpine:latest

# 全局设定工作目录为 /app
WORKDIR /app

# 安装运行时需要的 ca-certificates
RUN apk add --no-cache ca-certificates

# 从构建阶段拷贝编译生成的二进制文件
COPY --from=builder /app/api-playground .

# 暴露服务对应的所有端口
EXPOSE 8080 8081 8082 8083 8084 8085 8086

# 启动容器时默认执行的核心服务启动命令
ENTRYPOINT ["./api-playground"]
CMD ["start", "restful-inventory-manager"]
