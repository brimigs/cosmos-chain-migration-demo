package types

import "cosmossdk.io/collections"

// MigrationRecordKey is the prefix to retrieve all MigrationRecord
var MigrationRecordKey = collections.NewPrefix("migrationRecord/value/")
