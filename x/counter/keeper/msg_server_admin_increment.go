package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) AdminIncrement(ctx context.Context, msg *types.MsgAdminIncrement) (*types.MsgAdminIncrementResponse, error) {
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

	// 检查创建者是否是管理员（这里简化处理，实际应该从链上参数或权限系统获取）
	// 在这个示例中，我们假设管理员地址就是创建者地址
	if msg.Creator != msg.Admin {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "only admin can perform this operation")
	}

	// 获取目标地址的计数器
	var counter types.Counter
	found, err := k.Counter.Has(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	if found {
		counter, err = k.Counter.Get(ctx)
		if err != nil {
			return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
		}

		// 检查是否是目标地址的计数器
		if counter.Address == msg.Target {
			// 增加计数
			counter.Count++
		} else {
			// 为目标地址创建新的计数器
			counter = types.Counter{
				Address: msg.Target,
				Count:   1,
				Creator: msg.Creator,
			}
		}
	} else {
		// 如果计数器不存在，为目标地址创建新的
		counter = types.Counter{
			Address: msg.Target,
			Count:   1,
			Creator: msg.Creator,
		}
	}

	// 保存更新后的计数器
	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgAdminIncrementResponse{}, nil
}
