package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:             DefaultParams(),
		MigrationRecordMap: []MigrationRecord{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	migrationRecordIndexMap := make(map[string]struct{})

	for _, elem := range gs.MigrationRecordMap {
		index := fmt.Sprint(elem.Index)
		if _, ok := migrationRecordIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for migrationRecord")
		}
		migrationRecordIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
