package main

import (
	"fmt"

	websocketLiveChat "github.com/Zachary/api-playground/services/websocket/live_chat"
)

func main() {
	fmt.Println("Zachary 的本地服务 [WebSocket 实时聊天服务] 已启动，一切正常...")
	wsLiveChatServer := websocketLiveChat.NewWebSocketServer()
	wsLiveChatServer.StartServer()
}
