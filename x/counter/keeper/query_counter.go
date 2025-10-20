package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"github.com/example/planet/x/counter/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) GetCounter(ctx context.Context, req *types.QueryGetCounterRequest) (*types.QueryGetCounterResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.Counter.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetCounterResponse{Counter: val}, nil
}
