// counter.go
// 该文件实现了计数器模块核心操作的仿真测试逻辑
// 包括创建、更新和删除计数器的仿真操作

package simulation

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"
	"github.com/example/planet/x/counter/keeper"
	"github.com/example/planet/x/counter/types"
)

// SimulateMsgCreateCounter 模拟创建计数器的交易操作
// 该函数创建一个模拟的创建计数器消息并尝试执行
func SimulateMsgCreateCounter(
	ak types.AuthKeeper, // 认证Keeper
	bk types.BankKeeper, // 银行Keeper
	k keeper.Keeper, // 计数器Keeper
	txGen client.TxConfig, // 交易配置
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		// 随机选择一个账户作为操作者
		simAccount, _ := simtypes.RandomAcc(r, accs)

		// 创建创建计数器消息
		msg := &types.MsgCreateCounter{
			Creator: simAccount.Address.String(),
		}

		// 检查计数器是否已存在
		found, err := k.Counter.Has(ctx)
		if err == nil && found {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "Counter already exist"), nil, nil
		}

		// 构造交易上下文并执行交易
		txCtx := simulation.OperationInput{
			R:               r,
			App:             app,
			TxGen:           txGen,
			Cdc:             nil,
			Msg:             msg,
			Context:         ctx,
			SimAccount:      simAccount,
			ModuleName:      types.ModuleName,
			CoinsSpentInMsg: sdk.NewCoins(),
			AccountKeeper:   ak,
			Bankkeeper:      bk,
		}
		return simulation.GenAndDeliverTxWithRandFees(txCtx)
	}
}

// SimulateMsgUpdateCounter 模拟更新计数器的交易操作
// 该函数创建一个模拟的更新计数器消息并尝试执行
func SimulateMsgUpdateCounter(
	ak types.AuthKeeper, // 认证Keeper
	bk types.BankKeeper, // 银行Keeper
	k keeper.Keeper, // 计数器Keeper
	txGen client.TxConfig, // 交易配置
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		var (
			simAccount = simtypes.Account{}        // 模拟账户
			msg        = &types.MsgUpdateCounter{} // 更新计数器消息
		)

		// 获取现有的计数器
		counter, err := k.Counter.Get(ctx)
		if err != nil {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "counter store is empty"), nil, nil
		}

		// 获取计数器创建者的地址
		acc, err := ak.AddressCodec().StringToBytes(counter.Creator)
		if err != nil {
			return simtypes.OperationMsg{}, nil, err
		}

		// 查找创建者账户
		var found bool
		simAccount, found = simtypes.FindAccount(accs, sdk.AccAddress(acc))
		if !found {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "counter creator not found"), nil, nil
		}
		msg.Creator = simAccount.Address.String()

		// 构造交易上下文并执行交易
		txCtx := simulation.OperationInput{
			R:               r,
			App:             app,
			TxGen:           txGen,
			Cdc:             nil,
			Msg:             msg,
			Context:         ctx,
			SimAccount:      simAccount,
			ModuleName:      types.ModuleName,
			CoinsSpentInMsg: sdk.NewCoins(),
			AccountKeeper:   ak,
			Bankkeeper:      bk,
		}
		return simulation.GenAndDeliverTxWithRandFees(txCtx)
	}
}

// SimulateMsgDeleteCounter 模拟删除计数器的交易操作
// 该函数创建一个模拟的删除计数器消息并尝试执行
func SimulateMsgDeleteCounter(
	ak types.AuthKeeper, // 认证Keeper
	bk types.BankKeeper, // 银行Keeper
	k keeper.Keeper, // 计数器Keeper
	txGen client.TxConfig, // 交易配置
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		var (
			simAccount = simtypes.Account{}        // 模拟账户
			msg        = &types.MsgUpdateCounter{} // 删除计数器消息（这里可能有误，应为MsgDeleteCounter）
		)

		// 获取现有的计数器
		counter, err := k.Counter.Get(ctx)
		if err != nil {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "counter store is empty"), nil, nil
		}

		// 获取计数器创建者的地址
		acc, err := ak.AddressCodec().StringToBytes(counter.Creator)
		if err != nil {
			return simtypes.OperationMsg{}, nil, err
		}

		// 查找创建者账户
		var found bool
		simAccount, found = simtypes.FindAccount(accs, sdk.AccAddress(acc))
		if !found {
			return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "counter creator not found"), nil, nil
		}
		msg.Creator = simAccount.Address.String()

		// 构造交易上下文并执行交易
		txCtx := simulation.OperationInput{
			R:               r,
			App:             app,
			TxGen:           txGen,
			Cdc:             nil,
			Msg:             msg,
			Context:         ctx,
			SimAccount:      simAccount,
			ModuleName:      types.ModuleName,
			CoinsSpentInMsg: sdk.NewCoins(),
			AccountKeeper:   ak,
			Bankkeeper:      bk,
		}
		return simulation.GenAndDeliverTxWithRandFees(txCtx)
	}
}
