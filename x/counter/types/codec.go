// codec.go
// 该文件负责注册计数器模块的消息类型到编解码器
// 使得这些类型可以在序列化和反序列化过程中被正确识别

package types

import (
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterInterfaces 注册模块的消息接口实现
// 该函数将所有模块定义的消息类型注册到接口注册表中
func RegisterInterfaces(registrar codectypes.InterfaceRegistry) {
	// 注册管理员增加计数器消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgAdminIncrement{},
	)

	// 注册管理员减少计数器消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgAdminDecrement{},
	)

	// 注册减少计数器消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgDecrement{},
	)

	// 注册增加计数器消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgIncrement{},
	)

	// 注册创建和更新计数器消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgCreateCounter{},
		&MsgUpdateCounter{},
		&MsgDeleteCounter{},
	)

	// 注册更新参数消息
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgUpdateParams{},
	)

	// 注册消息服务描述符
	msgservice.RegisterMsgServiceDesc(registrar, &_Msg_serviceDesc)
}
