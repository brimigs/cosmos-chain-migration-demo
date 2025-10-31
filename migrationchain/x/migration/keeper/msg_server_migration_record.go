package keeper

import (
	"context"
	"errors"
	"fmt"

	"migrationchain/x/migration/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateMigrationRecord(ctx context.Context, msg *types.MsgCreateMigrationRecord) (*types.MsgCreateMigrationRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Check if the value already exists
	ok, err := k.MigrationRecord.Has(ctx, msg.Index)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	} else if ok {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
	}

	var migrationRecord = types.MigrationRecord{
		Creator: msg.Creator,
		Index:   msg.Index,
		Owner:   msg.Owner,
		Data:    msg.Data,
	}

	if err := k.MigrationRecord.Set(ctx, migrationRecord.Index, migrationRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgCreateMigrationRecordResponse{}, nil
}

func (k msgServer) UpdateMigrationRecord(ctx context.Context, msg *types.MsgUpdateMigrationRecord) (*types.MsgUpdateMigrationRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.MigrationRecord.Get(ctx, msg.Index)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	var migrationRecord = types.MigrationRecord{
		Creator: msg.Creator,
		Index:   msg.Index,
		Owner:   msg.Owner,
		Data:    msg.Data,
	}

	if err := k.MigrationRecord.Set(ctx, migrationRecord.Index, migrationRecord); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update migrationRecord")
	}

	return &types.MsgUpdateMigrationRecordResponse{}, nil
}

func (k msgServer) DeleteMigrationRecord(ctx context.Context, msg *types.MsgDeleteMigrationRecord) (*types.MsgDeleteMigrationRecordResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.MigrationRecord.Get(ctx, msg.Index)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.MigrationRecord.Remove(ctx, msg.Index); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove migrationRecord")
	}

	return &types.MsgDeleteMigrationRecordResponse{}, nil
}
