package keeper

import (
	"context"

	"testchain/x/faucet/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) RequestsByAddress(goCtx context.Context, req *types.QueryRequestsByAddressRequest) (*types.QueryRequestsByAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	// Validate address
	address, err := sdk.AccAddressFromBech32(req.Address)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid address")
	}

	// Get address state
	state := k.GetAddressState(ctx, address)

	return &types.QueryRequestsByAddressResponse{
		State: state,
	}, nil
}
