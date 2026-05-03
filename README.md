# api-playground

Zachary 的本地 API 测试沙盒，支持 RESTful, gRPC, GraphQL 和 WebSocket 接口。

## 如何运行

### 本地编译并运行

```bash
# 编译二进制文件
go build -o api-playground core_server.go

# 查看支持的服务列表
./api-playground start

# 示例：启动 RESTful 库存管理服务
./api-playground start restful-inventory-manager
```
