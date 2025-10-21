// query_params.go
// 该文件实现了计数器模块参数查询的处理逻辑
// 负责处理查询模块参数的请求

package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/example/planet/x/counter/types"
)

// Params 处理查询模块参数的请求
// 该方法返回当前模块的参数配置
func (q queryServer) Params(ctx context.Context, req *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	// 验证请求参数是否有效
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	// 从存储中获取参数
	params, err := q.k.Params.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, status.Error(codes.Internal, "internal error")
	}

	// 返回查询结果
	return &types.QueryParamsResponse{Params: params}, nil
}
