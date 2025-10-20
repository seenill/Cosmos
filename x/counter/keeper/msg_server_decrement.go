package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) Decrement(ctx context.Context, msg *types.MsgDecrement) (*types.MsgDecrementResponse, error) {
	// 验证创建者地址
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证目标地址
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 检查创建者是否有权限修改该地址的计数器（只有自己可以修改）
	if msg.Creator != msg.Address {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "can only decrement your own counter")
	}

	// 获取现有的计数器
	found, err := k.Counter.Has(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	if !found {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "counter not found")
	}

	counter, err := k.Counter.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// 检查是否是该地址的计数器
	if counter.Address != msg.Address {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "counter not found for this address")
	}

	// 减少计数（不能小于0）
	if counter.Count > 0 {
		counter.Count--
	}

	// 保存更新后的计数器
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgDecrementResponse{}, nil
}
