package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/example/planet/x/counter/types"
)

// Keeper 定义了计数器模块的Keeper结构
// Keeper负责管理模块的状态和业务逻辑
type Keeper struct {
	storeService corestore.KVStoreService // 存储服务，用于访问KV存储
	cdc          codec.Codec              // 编解码器，用于序列化和反序列化数据
	addressCodec address.Codec            // 地址编解码器，用于处理地址格式
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte // 权限地址，通常是治理模块账户

	Schema  collections.Schema              // 模块的Schema，用于管理存储结构
	Params  collections.Item[types.Params]  // 参数存储项
	Counter collections.Item[types.Counter] // 计数器存储项
}

// NewKeeper 创建一个新的Keeper实例
// 该函数初始化Keeper并设置所有必要的依赖项
func NewKeeper(
	storeService corestore.KVStoreService, // 存储服务
	cdc codec.Codec, // 编解码器
	addressCodec address.Codec, // 地址编解码器
	authority []byte, // 权限地址

) Keeper {
	// 验证权限地址格式是否有效
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	// 创建Schema构建器
	sb := collections.NewSchemaBuilder(storeService)

	// 初始化Keeper
	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		// 初始化参数存储项
		Params: collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		// 初始化计数器存储项
		Counter: collections.NewItem(sb, types.CounterKey, "counter", codec.CollValue[types.Counter](cdc))}

	// 构建Schema
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority 返回模块的权限地址
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
