package types

import (
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterInterfaces(registrar codectypes.InterfaceRegistry) {
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgAdminIncrement{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgAdminDecrement{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgDecrement{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgIncrement{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgCreateCounter{},
		&MsgUpdateCounter{},
		&MsgDeleteCounter{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registrar, &_Msg_serviceDesc)
}
