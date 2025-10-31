# Cosmos Chain Migration Demo

This demo shows how to spin up a Cosmos SDK chain locally, create state, take a snapshot, and compute a merkle root for migration to Solana.

## Overview

This repository contains:
- A complete Cosmos SDK blockchain built with Ignite CLI
- Custom migration module for storing migration-specific state
- Chain state snapshot at height 437
- Merkle root (AppHash) for verification

## Prerequisites

- Go 1.25.3+
- Ignite CLI v29.6.0+

## Chain Details

**Chain ID**: `migrationchain`
**Binary**: `migrationchaind`
**Snapshot Height**: 437
**AppHash (Merkle Root)**: `8D37B301D079293EB0831FECDF36165780DA1497607160769D64403CD73BBE82`

### Network Endpoints

- Tendermint RPC: http://0.0.0.0:26657
- Blockchain API: http://0.0.0.0:1317
- Token faucet: http://0.0.0.0:4500

### Accounts

Three accounts were created with the following addresses and initial balances:

| Account | Address | Initial Token | Initial Stake |
|---------|---------|---------------|---------------|
| alice | `cosmos1r0c95r5njf5vf9cf34sa33tztxuuld9yxmyk94` | 20,000 | 200,000,000 |
| bob | `cosmos1egtzrc3l37kxnvyce9nnykfnxwaj50gyu0sweg` | 10,000 | 100,000,000 |
| charlie | `cosmos1r8d355t56f7xe0tqqedv25eql29md8zgrejhu0` | 15,000 | 150,000,000 |

## State Created

### 1. Token Transfers

The following token transfers were executed:
- alice → bob: 1,000 token
- bob → charlie: 500 token
- charlie → alice: 300 token
- alice → charlie: 2,000 stake

### 2. Staking Operations

Delegation transactions:
- bob → validator: 10,000,000 stake
- charlie → validator: 15,000,000 stake

**Validator**: `cosmosvaloper1r0c95r5njf5vf9cf34sa33tztxuuld9yr0srfx`

### 3. Custom Module State

Created migration records in the custom `migration` module:

| Index | Owner | Data | Creator |
|-------|-------|------|---------|
| record1 | alice | "data for migration from alice" | cosmos1r0c95r5njf5vf9cf34sa33tztxuuld9yxmyk94 |
| record2 | bob | "bob's migration data" | cosmos1egtzrc3l37kxnvyce9nnykfnxwaj50gyu0sweg |
| record3 | charlie | "charlie's important state" | cosmos1r8d355t56f7xe0tqqedv25eql29md8zgrejhu0 |

## Starting the Chain

```bash
cd migrationchain
ignite chain serve
```

The chain will build, initialize accounts, and start producing blocks.

## Querying State

### Check Balances

```bash
migrationchaind query bank balances <address> --node http://localhost:26657
```

### List Migration Records

```bash
migrationchaind query migration list-migration-record --node http://localhost:26657
```

### Check Staking Delegations

```bash
migrationchaind query staking delegations <address> --node http://localhost:26657
```

### Query Block Information

```bash
curl http://localhost:26657/block?height=437
```

## Snapshot and Merkle Root

### Chain State Snapshot

The complete chain state at height 437 is exported to:
```
chain-snapshot.json
```

To recreate the snapshot:
```bash
# Stop the chain first
migrationchaind export --output-document chain-snapshot.json
```

### Block Header with AppHash

The block header at height 437 (containing the merkle root) is saved to:
```
block-437.json
```

The **AppHash** (merkle root) at height 437:
```
8D37B301D079293EB0831FECDF36165780DA1497607160769D64403CD73BBE82
```

This hash represents the merkle root of all module state in the Cosmos SDK chain, computed from:
1. Individual IAVL+ tree merkle roots for each module (auth, bank, staking, migration, etc.)
2. Combined into a simple merkle tree to produce the final AppHash

## Verification

To verify the merkle root matches the block header:

```bash
curl -s 'http://localhost:26657/block?height=437' | grep app_hash
```

## Migration to Solana

The exported state (`chain-snapshot.json`) contains all account balances, staking information, and custom module data. The AppHash serves as a cryptographic commitment to this state, which can be verified during migration to Solana.

### Key State Elements for Migration:

1. **Account Balances**: All token and stake balances from the bank module
2. **Staking State**: Delegations and validator information
3. **Custom Module Data**: Migration records with owner and data fields
4. **Merkle Root**: AppHash for state verification

## Files in This Repository

- `migrationchain/` - Complete Cosmos SDK blockchain source code
- `chain-snapshot.json` - Exported state at height 437 (20KB)
- `block-437.json` - Block header with AppHash
- `README.md` - This documentation