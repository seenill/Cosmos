package counter

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	countersimulation "github.com/example/planet/x/counter/simulation"
	"github.com/example/planet/x/counter/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	counterGenesis := types.GenesisState{
		Params: types.DefaultParams(),
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&counterGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateCounter          = "op_weight_msg_counter"
		defaultWeightMsgCreateCounter int = 100
	)

	var weightMsgCreateCounter int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateCounter, &weightMsgCreateCounter, nil,
		func(_ *rand.Rand) {
			weightMsgCreateCounter = defaultWeightMsgCreateCounter
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateCounter,
		countersimulation.SimulateMsgCreateCounter(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateCounter          = "op_weight_msg_counter"
		defaultWeightMsgUpdateCounter int = 100
	)

	var weightMsgUpdateCounter int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateCounter, &weightMsgUpdateCounter, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateCounter = defaultWeightMsgUpdateCounter
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateCounter,
		countersimulation.SimulateMsgUpdateCounter(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteCounter          = "op_weight_msg_counter"
		defaultWeightMsgDeleteCounter int = 100
	)

	var weightMsgDeleteCounter int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteCounter, &weightMsgDeleteCounter, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteCounter = defaultWeightMsgDeleteCounter
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteCounter,
		countersimulation.SimulateMsgDeleteCounter(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
