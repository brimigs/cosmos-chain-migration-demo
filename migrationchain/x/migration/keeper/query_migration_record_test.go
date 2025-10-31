package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"migrationchain/x/migration/keeper"
	"migrationchain/x/migration/types"
)

func createNMigrationRecord(keeper keeper.Keeper, ctx context.Context, n int) []types.MigrationRecord {
	items := make([]types.MigrationRecord, n)
	for i := range items {
		items[i].Index = strconv.Itoa(i)
		items[i].Owner = strconv.Itoa(i)
		items[i].Data = strconv.Itoa(i)
		_ = keeper.MigrationRecord.Set(ctx, items[i].Index, items[i])
	}
	return items
}

func TestMigrationRecordQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNMigrationRecord(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetMigrationRecordRequest
		response *types.QueryGetMigrationRecordResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetMigrationRecordRequest{
				Index: msgs[0].Index,
			},
			response: &types.QueryGetMigrationRecordResponse{MigrationRecord: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetMigrationRecordRequest{
				Index: msgs[1].Index,
			},
			response: &types.QueryGetMigrationRecordResponse{MigrationRecord: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetMigrationRecordRequest{
				Index: strconv.Itoa(100000),
			},
			err: status.Error(codes.NotFound, "not found"),
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := qs.GetMigrationRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestMigrationRecordQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNMigrationRecord(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllMigrationRecordRequest {
		return &types.QueryAllMigrationRecordRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListMigrationRecord(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.MigrationRecord), step)
			require.Subset(t, msgs, resp.MigrationRecord)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListMigrationRecord(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.MigrationRecord), step)
			require.Subset(t, msgs, resp.MigrationRecord)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListMigrationRecord(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.MigrationRecord)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListMigrationRecord(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
