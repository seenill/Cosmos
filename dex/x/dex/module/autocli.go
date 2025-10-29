package dex

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"dex/x/dex/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod: "ListOrder",
					Use:       "list-order",
					Short:     "List all order",
				},
				{
					RpcMethod:      "GetOrder",
					Use:            "get-order [id]",
					Short:          "Gets a order by id",
					Alias:          []string{"show-order"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "CreateOrder",
					Use:            "create-order [source-token] [dest-token] [state] [buyer]",
					Short:          "Create order",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "source_token"}, {ProtoField: "dest_token"}, {ProtoField: "state"}, {ProtoField: "buyer"}},
				},
				{
					RpcMethod:      "UpdateOrder",
					Use:            "update-order [id] [source-token] [dest-token] [state] [buyer]",
					Short:          "Update order",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}, {ProtoField: "source_token"}, {ProtoField: "dest_token"}, {ProtoField: "state"}, {ProtoField: "buyer"}},
				},
				{
					RpcMethod:      "DeleteOrder",
					Use:            "delete-order [id]",
					Short:          "Delete order",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "CancelOrder",
					Use:            "cancel-order [id]",
					Short:          "Send a cancel-order tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "ApproveOrder",
					Use:            "approve-order [id]",
					Short:          "Send a approve-order tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
