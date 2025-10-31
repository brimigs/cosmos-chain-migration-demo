package keeper

import (
	"context"
	"errors"

	"migrationchain/x/migration/types"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListMigrationRecord(ctx context.Context, req *types.QueryAllMigrationRecordRequest) (*types.QueryAllMigrationRecordResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	migrationRecords, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.MigrationRecord,
		req.Pagination,
		func(_ string, value types.MigrationRecord) (types.MigrationRecord, error) {
			return value, nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllMigrationRecordResponse{MigrationRecord: migrationRecords, Pagination: pageRes}, nil
}

func (q queryServer) GetMigrationRecord(ctx context.Context, req *types.QueryGetMigrationRecordRequest) (*types.QueryGetMigrationRecordResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.MigrationRecord.Get(ctx, req.Index)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetMigrationRecordResponse{MigrationRecord: val}, nil
}
