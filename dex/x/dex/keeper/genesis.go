package keeper

import (
	"context"

	"dex/x/dex/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	for _, elem := range genState.OrderList {
		if err := k.Order.Set(ctx, elem.Id, elem); err != nil {
			return err
		}
	}

	if err := k.OrderSeq.Set(ctx, genState.OrderCount); err != nil {
		return err
	}
	return k.Params.Set(ctx, genState.Params)
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	err = k.Order.Walk(ctx, nil, func(key uint64, elem types.Order) (bool, error) {
		genesis.OrderList = append(genesis.OrderList, elem)
		return false, nil
	})
	if err != nil {
		return nil, err
	}

	genesis.OrderCount, err = k.OrderSeq.Peek(ctx)
	if err != nil {
		return nil, err
	}

	return genesis, nil
}
