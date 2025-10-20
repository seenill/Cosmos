package keeper

import (
	"context"

	"github.com/example/planet/x/counter/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) GetCounter(ctx context.Context, req *types.QueryGetCounterRequest) (*types.QueryGetCounterResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	// 获取计数器
	counter, err := q.k.Counter.Get(ctx)
	if err != nil {
		return nil, status.Error(codes.NotFound, "not found")
	}

	// 如果请求指定了地址，则检查是否匹配
	if req.Address != "" && counter.Address != req.Address {
		return nil, status.Error(codes.NotFound, "counter not found for this address")
	}

	return &types.QueryGetCounterResponse{Counter: counter}, nil
}
