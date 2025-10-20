package keeper

import (
	"context"

	"github.com/example/planet/x/counter/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetCounter 处理查询计数器的请求
// 该方法根据地址查询对应的计数器信息
func (q queryServer) GetCounter(ctx context.Context, req *types.QueryGetCounterRequest) (*types.QueryGetCounterResponse, error) {
	// 验证请求参数是否有效
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	// 从存储中获取计数器
	counter, err := q.k.Counter.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}

	// 如果请求指定了地址，则检查是否匹配
	if req.Address != "" && counter.Address != req.Address {
		return nil, status.Error(codes.NotFound, "counter not found for this address")
	}

	// 返回查询结果
	return &types.QueryGetCounterResponse{Counter: counter}, nil
}
