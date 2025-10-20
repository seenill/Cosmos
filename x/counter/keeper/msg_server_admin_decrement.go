package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/example/planet/x/counter/types"
)

func (k msgServer) AdminDecrement(ctx context.Context, msg *types.MsgAdminDecrement) (*types.MsgAdminDecrementResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgAdminDecrementResponse{}, nil
}
