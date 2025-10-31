package migration

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"migrationchain/testutil/sample"
	migrationsimulation "migrationchain/x/migration/simulation"
	"migrationchain/x/migration/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	migrationGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		MigrationRecordMap: []types.MigrationRecord{{Creator: sample.AccAddress(),
			Index: "0",
		}, {Creator: sample.AccAddress(),
			Index: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&migrationGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateMigrationRecord          = "op_weight_msg_migration"
		defaultWeightMsgCreateMigrationRecord int = 100
	)

	var weightMsgCreateMigrationRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateMigrationRecord, &weightMsgCreateMigrationRecord, nil,
		func(_ *rand.Rand) {
			weightMsgCreateMigrationRecord = defaultWeightMsgCreateMigrationRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateMigrationRecord,
		migrationsimulation.SimulateMsgCreateMigrationRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateMigrationRecord          = "op_weight_msg_migration"
		defaultWeightMsgUpdateMigrationRecord int = 100
	)

	var weightMsgUpdateMigrationRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateMigrationRecord, &weightMsgUpdateMigrationRecord, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateMigrationRecord = defaultWeightMsgUpdateMigrationRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateMigrationRecord,
		migrationsimulation.SimulateMsgUpdateMigrationRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteMigrationRecord          = "op_weight_msg_migration"
		defaultWeightMsgDeleteMigrationRecord int = 100
	)

	var weightMsgDeleteMigrationRecord int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteMigrationRecord, &weightMsgDeleteMigrationRecord, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteMigrationRecord = defaultWeightMsgDeleteMigrationRecord
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteMigrationRecord,
		migrationsimulation.SimulateMsgDeleteMigrationRecord(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
