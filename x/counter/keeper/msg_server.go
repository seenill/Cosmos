// msg_server.go
// 该文件定义了计数器模块的消息服务接口实现
// 负责处理所有交易消息的执行逻辑

package keeper

import (
	"github.com/example/planet/x/counter/types"
)

// msgServer 结构体实现了types.MsgServer接口
// 它包装了Keeper结构体，提供消息处理功能
type msgServer struct {
	Keeper // 嵌入Keeper结构体以访问其方法和字段
}

// NewMsgServerImpl 返回提供的Keeper的MsgServer接口实现
// 该函数创建并返回一个消息服务器实例
func NewMsgServerImpl(keeper Keeper) types.MsgServer {
	return &msgServer{Keeper: keeper}
}

// 确保msgServer实现了types.MsgServer接口
var _ types.MsgServer = msgServer{}
