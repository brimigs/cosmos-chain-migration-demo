package migration

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"migrationchain/x/migration/types"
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
					RpcMethod: "ListMigrationRecord",
					Use:       "list-migration-record",
					Short:     "List all migrationRecord",
				},
				{
					RpcMethod:      "GetMigrationRecord",
					Use:            "get-migration-record [id]",
					Short:          "Gets a migrationRecord",
					Alias:          []string{"show-migration-record"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}},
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
					RpcMethod:      "CreateMigrationRecord",
					Use:            "create-migration-record [index] [owner] [data]",
					Short:          "Create a new migrationRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}, {ProtoField: "owner"}, {ProtoField: "data"}},
				},
				{
					RpcMethod:      "UpdateMigrationRecord",
					Use:            "update-migration-record [index] [owner] [data]",
					Short:          "Update migrationRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}, {ProtoField: "owner"}, {ProtoField: "data"}},
				},
				{
					RpcMethod:      "DeleteMigrationRecord",
					Use:            "delete-migration-record [index]",
					Short:          "Delete migrationRecord",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
