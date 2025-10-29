package counter

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"github.com/example/planet/x/counter/types"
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
					RpcMethod: "GetCounter",
					Use:       "get-counter",
					Short:     "Gets a counter",
					Alias:     []string{"show-counter"},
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
					RpcMethod:      "CreateCounter",
					Use:            "create-counter [address] [count]",
					Short:          "Create counter",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}, {ProtoField: "count"}},
				},
				{
					RpcMethod:      "UpdateCounter",
					Use:            "update-counter [address] [count]",
					Short:          "Update counter",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}, {ProtoField: "count"}},
				},
				{
					RpcMethod: "DeleteCounter",
					Use:       "delete-counter",
					Short:     "Delete counter",
				},
				{
					RpcMethod:      "Increment",
					Use:            "increment [address]",
					Short:          "Send a increment tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}},
				},
				{
					RpcMethod:      "Decrement",
					Use:            "decrement [address]",
					Short:          "Send a decrement tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}},
				},
				{
					RpcMethod:      "AdminDecrement",
					Use:            "admin-decrement [admin] [target]",
					Short:          "Send a admin-decrement tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "admin"}, {ProtoField: "target"}},
				},
				{
					RpcMethod:      "AdminIncrement",
					Use:            "admin-increment [admin] [target]",
					Short:          "Send a admin-increment tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "admin"}, {ProtoField: "target"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
