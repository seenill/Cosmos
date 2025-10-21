// query.go
// 该文件定义了计数器模块的查询服务接口实现
// 负责处理所有查询请求的执行逻辑

package keeper

import (
	"github.com/example/planet/x/counter/types"
)

// 确保queryServer实现了types.QueryServer接口
var _ types.QueryServer = queryServer{}

// NewQueryServerImpl 返回提供的Keeper的QueryServer接口实现
// 该函数创建并返回一个查询服务器实例
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return queryServer{k}
}

// queryServer 结构体实现了types.QueryServer接口
// 它包装了Keeper结构体，提供查询处理功能
type queryServer struct {
	k Keeper // Keeper实例，用于访问状态和业务逻辑
}
