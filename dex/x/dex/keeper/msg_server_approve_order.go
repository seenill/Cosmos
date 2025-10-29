package keeper

import (
	"context"
	"fmt"

	"dex/x/dex/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) ApproveOrder(goCtx context.Context, msg *types.MsgApproveOrder) (*types.MsgApproveOrderResponse, error) {
	// 验证创建者地址
	ctx := sdk.UnwrapSDKContext(goCtx)
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid creator address")
	}

	// 获取订单
	order, err := k.Order.Get(ctx, msg.Id)
	if err != nil {
		return nil, errorsmod.Wrap(err, fmt.Sprintf("order %d doesn't exist", msg.Id))
	}

	// 检查订单状态
	if order.State != "created" {
		return nil, errorsmod.Wrapf(types.ErrWrongOrderState, "expected 'created', got '%s'", order.State)
	}

	// 解析卖家和买家地址
	seller, err := sdk.AccAddressFromBech32(order.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid seller address")
	}

	buyer, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid buyer address")
	}

	// 买家支付 source_token 给卖家
	if err := k.bankKeeper.SendCoins(ctx, buyer, seller, sdk.NewCoins(order.SourceToken)); err != nil {
		return nil, errorsmod.Wrap(err, "failed to send coins from buyer to seller")
	}

	// 从模块账户转出 dest_token 给买家
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, buyer, sdk.NewCoins(order.DestToken)); err != nil {
		return nil, errorsmod.Wrap(err, "failed to send coins from module to buyer")
	}

	// 更新订单状态
	order.Buyer = msg.Creator
	order.State = "approved"
	if err := k.Order.Set(ctx, msg.Id, order); err != nil {
		return nil, errorsmod.Wrap(err, "failed to update order")
	}

	return &types.MsgApproveOrderResponse{}, nil
}
