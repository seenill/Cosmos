package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

// AdminDecrement 处理管理员减少计数器的交易消息
// 该方法允许管理员减少任意用户的计数器值，但不能小于0
func (k msgServer) AdminDecrement(ctx context.Context, msg *types.MsgAdminDecrement) (*types.MsgAdminDecrementResponse, error) {
	// 验证创建者地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证管理员地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Admin); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid admin address: %s", err))
	}

	// 验证目标地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Target); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 权限检查：只有管理员可以执行此操作
	if msg.Creator != msg.Admin {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "only admin can perform this operation")
	}

	// 检查目标地址的计数器是否存在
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
	if counter.Address != msg.Target {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "counter not found for target address")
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
	return &types.MsgAdminDecrementResponse{}, nil
}
