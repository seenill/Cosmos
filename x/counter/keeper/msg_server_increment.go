package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) Increment(ctx context.Context, msg *types.MsgIncrement) (*types.MsgIncrementResponse, error) {
	// 验证创建者地址
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid creator address: %s", err))
	}

	// 验证目标地址
	if _, err := k.addressCodec.StringToBytes(msg.Address); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid target address: %s", err))
	}

	// 检查创建者是否有权限修改该地址的计数器（只有自己或管理员可以修改）
	if msg.Creator != msg.Address {
		// 这里可以添加管理员检查逻辑
		// 暂时我们只允许用户修改自己的计数器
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
			// 创建新的计数器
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
		// 如果计数器不存在，创建新的
		counter = types.Counter{
			Address: msg.Address,
			Count:   1,
			Creator: msg.Creator,
		}
	}

	// 保存更新后的计数器
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgIncrementResponse{}, nil
}
