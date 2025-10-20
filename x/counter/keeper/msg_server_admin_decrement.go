package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) AdminDecrement(ctx context.Context, msg *types.MsgAdminDecrement) (*types.MsgAdminDecrementResponse, error) {
	// 验证创建者地址
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证管理员地址
	if _, err := k.addressCodec.StringToBytes(msg.Admin); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid admin address: %s", err))
	}

	// 验证目标地址
	if _, err := k.addressCodec.StringToBytes(msg.Target); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 检查创建者是否是管理员
	if msg.Creator != msg.Admin {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "only admin can perform this operation")
	}

	// 获取目标地址的计数器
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

	// 检查是否是目标地址的计数器
	if counter.Address != msg.Target {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "counter not found for target address")
	}

	// 减少计数（不能小于0）
	if counter.Count > 0 {
		counter.Count--
	}

	// 保存更新后的计数器
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgAdminDecrementResponse{}, nil
}
