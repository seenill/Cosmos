package keeper

import (
	"context"
	"errors"
	"fmt"

	"dex/x/dex/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateOrder(ctx context.Context, msg *types.MsgCreateOrder) (*types.MsgCreateOrderResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	nextId, err := k.OrderSeq.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "failed to get next id")
	}

	// 将卖家的 dest_token 锁定到模块账户
	seller, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid creator address")
	}

	// 将 dest_token 从卖家转移到模块账户进行托管
	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		ctx,
		seller,
		types.ModuleName,
		sdk.NewCoins(msg.DestToken),
	); err != nil {
		return nil, errorsmod.Wrap(err, "failed to lock dest_token in module account")
	}

	var order = types.Order{
		Id:          nextId,
		Creator:     msg.Creator,
		SourceToken: msg.SourceToken,
		DestToken:   msg.DestToken,
		State:       msg.State,
		Buyer:       msg.Buyer,
	}

	if err = k.Order.Set(
		ctx,
		nextId,
		order,
	); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to set order")
	}

	return &types.MsgCreateOrderResponse{
		Id: nextId,
	}, nil
}

func (k msgServer) UpdateOrder(ctx context.Context, msg *types.MsgUpdateOrder) (*types.MsgUpdateOrderResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	var order = types.Order{
		Creator:     msg.Creator,
		Id:          msg.Id,
		SourceToken: msg.SourceToken,
		DestToken:   msg.DestToken,
		State:       msg.State,
		Buyer:       msg.Buyer,
	}

	// Checks that the element exists
	val, err := k.Order.Get(ctx, msg.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.Id))
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to get order")
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.Order.Set(ctx, msg.Id, order); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update order")
	}

	return &types.MsgUpdateOrderResponse{}, nil
}

func (k msgServer) DeleteOrder(ctx context.Context, msg *types.MsgDeleteOrder) (*types.MsgDeleteOrderResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Checks that the element exists
	val, err := k.Order.Get(ctx, msg.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.Id))
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to get order")
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.Order.Remove(ctx, msg.Id); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to delete order")
	}

	return &types.MsgDeleteOrderResponse{}, nil
}
