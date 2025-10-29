package keeper

import (
	"context"
	"fmt"

	"dex/x/dex/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CancelOrder(goCtx context.Context, msg *types.MsgCancelOrder) (*types.MsgCancelOrderResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	// 验证地址
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// 获取订单
	order, err := k.Order.Get(ctx, msg.Id)
	if err != nil {
		return nil, errorsmod.Wrap(err, fmt.Sprintf("order %d doesn't exist", msg.Id))
	}
	//只有订单的创建者（order.Creator）有权取消订单，这里校验消息发送者（msg.Creator）是否与订单创建者一致。
	if order.Creator != msg.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "Cannot cancel: not the creator")
	}

	if order.State != "created" {
		return nil, errorsmod.Wrapf(types.ErrWrongOrderState, "%v", order.State)
	}
	creator, _ := sdk.AccAddressFromBech32(order.Creator)
	k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, creator, sdk.NewCoins(order.SourceToken))
	order.State = "cancelled"
	if err := k.Order.Set(ctx, msg.Id, order); err != nil {
		return nil, errorsmod.Wrap(err, "failed to update order")
	}
	return &types.MsgCancelOrderResponse{}, nil
}
