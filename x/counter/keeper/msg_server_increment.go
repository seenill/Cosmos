package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

// Increment 处理增加计数器的交易消息
// 该方法允许用户增加自己的计数器值
func (k msgServer) Increment(ctx context.Context, msg *types.MsgIncrement) (*types.MsgIncrementResponse, error) {
	// 验证创建者地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证目标地址格式是否有效
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 权限检查：用户只能增加自己的计数器
	// 这里简化处理，实际应用中可能需要更复杂的权限系统
	if msg.Creator != msg.Address {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "can only increment your own counter")
	}

	// 获取现有的计数器，如果不存在则创建新的
	var counter types.Counter
	found, err := k.Counter.Has(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	if found {
		// 如果计数器存在，获取它并增加计数
		counter, err = k.Counter.Get(ctx)
		if err != nil {
			return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
		}

		// 检查是否是该地址的计数器
		if counter.Address != msg.Address {
			// 为目标地址创建新的计数器
			counter = types.Counter{
				Address: msg.Address,
				Count:   1,
				Creator: msg.Creator,
			}
		} else {
			// 增加计数
			counter.Count++
		}
	} else {
		// 如果计数器不存在，为目标地址创建新的
		counter = types.Counter{
			Address: msg.Address,
			Count:   1,
			Creator: msg.Creator,
		}
	}

	// 保存更新后的计数器到存储
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// 返回成功的响应
	return &types.MsgIncrementResponse{}, nil
}
