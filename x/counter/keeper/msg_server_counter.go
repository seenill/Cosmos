package keeper

import (
	"context"
	"fmt"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) CreateCounter(ctx context.Context, msg *types.MsgCreateCounter) (*types.MsgCreateCounterResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Check if the value already exists
	found, err := k.Counter.Has(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}
	if found {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "already set")
	}

	var counter = types.Counter{
		Creator: msg.Creator,
		Address: msg.Address,
		Count:   msg.Count,
	}

	if err := k.Counter.Set(
		ctx,
		counter,
	); err != nil {
		return nil, err
	}

	return &types.MsgCreateCounterResponse{}, nil
}

func (k msgServer) UpdateCounter(ctx context.Context, msg *types.MsgUpdateCounter) (*types.MsgUpdateCounterResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Check if the value exists
	valFound, err := k.Counter.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "not set")
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != valFound.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	var counter = types.Counter{
		Creator: msg.Creator,
		Address: msg.Address,
		Count:   msg.Count,
	}

	if err := k.Counter.Set(ctx, counter); err != nil {
		return nil, err
	}

	return &types.MsgUpdateCounterResponse{}, nil
}

func (k msgServer) DeleteCounter(ctx context.Context, msg *types.MsgDeleteCounter) (*types.MsgDeleteCounterResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Check if the value exists
	val, err := k.Counter.Get(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "not set")
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.Counter.Remove(ctx); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgDeleteCounterResponse{}, nil
}
