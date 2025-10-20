package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

// Decrement 处理减少计数器的交易消息
// 该方法允许用户减少自己的计数器值，但不能小于0
func (k msgServer) Decrement(ctx context.Context, msg *types.MsgDecrement) (*types.MsgDecrementResponse, error) {
	// 验证创建者地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证目标地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 权限检查：用户只能减少自己的计数器
	if msg.Creator != msg.Address {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "can only decrement your own counter")
	}

	// 检查计数器是否存在
	found, err := k.Counter.Has(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// 如果计数器不存在，返回错误
	if !found {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "counter not found")
	}

	// 获取现有的计数器
	counter, err := k.Counter.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// 验证计数器是否属于目标地址
	if counter.Address != msg.Address {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "counter not found for this address")
	}

	// 减少计数（不能小于0）
	if counter.Count > 0 {
		counter.Count--
	}
	// 如果已经是0，则保持不变

	// 保存更新后的计数器到存储
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// 返回成功的响应
	return &types.MsgDecrementResponse{}, nil
}
