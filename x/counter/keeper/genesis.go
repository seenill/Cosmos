// genesis.go
// 该文件负责处理计数器模块的创世状态初始化和导出

package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/example/planet/x/counter/types"
)

// InitGenesis 从创世状态初始化模块状态
// 该函数在区块链启动时调用，用于设置初始状态
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	// 如果创世状态中包含计数器数据，则设置到存储中
	if genState.Counter != nil {
		if err := k.Counter.Set(ctx, *genState.Counter); err != nil {
			return err
		}
	}

	// 设置模块参数
	return k.Params.Set(ctx, genState.Params)
}

// ExportGenesis 导出当前模块状态为创世状态
// 该函数在导出区块链状态时调用
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	// 创建默认创世状态
	genesis := types.DefaultGenesis()

	// 获取当前参数设置
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	// 获取当前计数器状态
	counter, err := k.Counter.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}
	genesis.Counter = &counter

	return genesis, nil
}
