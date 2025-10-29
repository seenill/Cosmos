// keeper_test.go
// 该文件包含计数器模块Keeper功能的测试基础设置

package keeper_test

import (
	"context"
	"testing"

	"cosmossdk.io/core/address"
	storetypes "cosmossdk.io/store/types"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/example/planet/x/counter/keeper"
	module "github.com/example/planet/x/counter/module"
	"github.com/example/planet/x/counter/types"
)

// fixture 结构体用于保存测试环境的各个组件
type fixture struct {
	ctx          context.Context // 测试上下文
	keeper       keeper.Keeper   // 计数器Keeper实例
	addressCodec address.Codec   // 地址编解码器
}

// initFixture 初始化测试环境
// 该函数创建并配置测试所需的各个组件
func initFixture(t *testing.T) *fixture {
	t.Helper()

	// 创建测试编码配置
	encCfg := moduletestutil.MakeTestEncodingConfig(module.AppModule{})

	// 创建地址编解码器
	addressCodec := addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix())

	// 创建存储键
	storeKey := storetypes.NewKVStoreKey(types.StoreKey)

	// 创建存储服务
	storeService := runtime.NewKVStoreService(storeKey)

	// 创建测试上下文
	ctx := testutil.DefaultContextWithDB(t, storeKey, storetypes.NewTransientStoreKey("transient_test")).Ctx

	// 创建权限地址（治理模块地址）
	authority := authtypes.NewModuleAddress(types.GovModuleName)

	// 创建Keeper实例
	k := keeper.NewKeeper(
		storeService,
		encCfg.Codec,
		addressCodec,
		authority,
	)

	// 初始化参数
	if err := k.Params.Set(ctx, types.DefaultParams()); err != nil {
		t.Fatalf("failed to set params: %v", err)
	}

	// 返回测试环境
	return &fixture{
		ctx:          ctx,
		keeper:       k,
		addressCodec: addressCodec,
	}
}
