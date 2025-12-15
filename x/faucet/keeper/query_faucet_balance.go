package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"testchain/x/faucet/types"
)

func (k Keeper) FaucetBalance(goCtx context.Context, req *types.QueryFaucetBalanceRequest) (*types.QueryFaucetBalanceResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get module account address
	moduleAddr := k.accountKeeper.GetModuleAddress(types.ModuleName)
	if moduleAddr == nil {
		return nil, status.Error(codes.Internal, "module account not found")
	}

	// Get default denom (stake)
	denom := sdk.DefaultBondDenom

	// Get balance
	balance := k.bankKeeper.GetBalance(ctx, moduleAddr, denom)

	return &types.QueryFaucetBalanceResponse{
		Balance: balance,
	}, nil
}
