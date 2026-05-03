package main

import (
	"fmt"
	"os"

	graphqlInventory "github.com/Zachary/api-playground/services/graphql/inventory_management"
	grpcInventory "github.com/Zachary/api-playground/services/grpc/inventory_management"
	grpcUserRegistration "github.com/Zachary/api-playground/services/grpc/user_registration"
	restfulInventory "github.com/Zachary/api-playground/services/restful/inventory_management"
	restfulTaskManagement "github.com/Zachary/api-playground/services/restful/task_management"
	websocketLiveChat "github.com/Zachary/api-playground/services/websocket/live_chat"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "api-playground",
		Short: "API Playground - Zachary 的 API 测试沙盒",
		Long:  `Zachary 的本地 API 测试沙盒，支持 RESTful, gRPC, GraphQL 和 WebSocket 接口，方便进行 API 测试与练习！`,
	}

	var startCmd = &cobra.Command{
		Use:   "start [api-type]",
		Short: "启动指定的 API 沙盒服务",
		Long: `启动指定的 API 沙盒服务：
可用选项：
- restful-inventory-manager
- graphql-inventory-manager
- grpc-inventory-manager
- restful-task-manager
- grpc-user-registration
- websocket-live-chat`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			apiType := args[0]

			switch apiType {
			case "restful-inventory-manager":
				fmt.Println("Zachary 的本地服务 [RESTful 订单/库存管理系统] 已启动，一切正常...")
				restfulInventory.StartServer()
			case "graphql-inventory-manager":
				fmt.Println("Zachary 的本地服务 [GraphQL 库存管理系统] 已启动，一切正常...")
				graphqlInventory.StartServer()
			case "grpc-inventory-manager":
				fmt.Println("Zachary 的本地服务 [gRPC 库存管理系统] 已启动，一切正常...")
				grpcInventory.StartServer()
			case "restful-task-manager":
				fmt.Println("Zachary 的本地服务 [RESTful 任务管理系统] 已启动，一切正常...")
				restfulTaskManagement.StartServer()
			case "grpc-user-registration":
				fmt.Println("Zachary 的本地服务 [gRPC 用户注册与登录系统] 已启动，一切正常...")
				grpcUserRegistration.StartServer()
			case "websocket-live-chat":
				fmt.Println("Zachary 的本地服务 [WebSocket 实时聊天系统] 已启动，一切正常...")
				wsLiveChatServer := websocketLiveChat.NewWebSocketServer()
				wsLiveChatServer.StartServer()
			default:
				fmt.Printf("无效的 API 类型: %s\n", apiType)
				fmt.Println("可用选项: restful-inventory-manager, graphql-inventory-manager, grpc-inventory-manager, restful-task-manager, grpc-user-registration, websocket-live-chat")
			}
		},
	}

	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.AddCommand(startCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
