// expected_keepers.go
// 该文件定义了计数器模块依赖的其他模块Keeper接口
// 通过接口定义实现模块间的解耦

package types

import (
	"context"

	"cosmossdk.io/core/address"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// AuthKeeper 定义了认证模块的期望接口
// 计数器模块需要使用认证模块的功能
type AuthKeeper interface {
	// AddressCodec 返回地址编解码器
	AddressCodec() address.Codec

	// GetAccount 根据地址获取账户信息（仅用于仿真）
	GetAccount(context.Context, sdk.AccAddress) sdk.AccountI // only used for simulation
	// Methods imported from account should be defined here
	// 从账户模块导入的方法应在此处定义
}

// BankKeeper 定义了银行模块的期望接口
// 计数器模块可能需要使用银行模块的功能（如手续费处理）
type BankKeeper interface {
	// SpendableCoins 返回账户可花费的代币
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins
	// Methods imported from bank should be defined here
	// 从银行模块导入的方法应在此处定义
}

// ParamSubspace 定义了参数子空间的期望接口
// 用于处理模块参数的获取和设置
type ParamSubspace interface {
	// Get 获取指定键的参数值
	Get(context.Context, []byte, interface{})

	// Set 设置指定键的参数值
	Set(context.Context, []byte, interface{})
}
