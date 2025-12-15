package keeper

import (
	"context"

	"testchain/x/faucet/types"

	"cosmossdk.io/math"

	sdkerrors "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Request(goCtx context.Context, msg *types.MsgRequest) (*types.MsgRequestResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get requester address
	requester, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	// Get params
	params := k.GetParams(ctx)

	// Validate: amount <= max_per_request
	if msg.Amount > params.MaxPerRequest {
		return nil, types.ErrExceedsMaxPerRequest
	}

	// Get address state
	state := k.GetAddressState(ctx, requester)

	// Check: total_received + amount <= max_per_address
	if state.TotalReceived+msg.Amount > params.MaxPerAddress {
		return nil, types.ErrExceedsMaxPerAddress
	}

	// Get module account address
	moduleAddr := k.accountKeeper.GetModuleAddress(types.ModuleName)
	if moduleAddr == nil {
		return nil, sdkerrors.Wrapf(types.ErrInsufficientFaucetBalance, "module account not found")
	}

	// Check module account has sufficient balance
	denom := sdk.DefaultBondDenom
	balance := k.bankKeeper.GetBalance(ctx, moduleAddr, denom)
	requestedCoins := sdk.NewCoin(denom, math.NewIntFromUint64(msg.Amount))

	if balance.IsLT(requestedCoins) {
		return nil, types.ErrInsufficientFaucetBalance
	}

	// Send coins from module to requester
	err = k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, requester, sdk.Coins{requestedCoins})
	if err != nil {
		return nil, err
	}

	// Record request (updates total_received and adds request record)
	k.RecordRequest(ctx, requester, msg.Amount)

	// Emit event
	ctx.EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeRequest,
			sdk.NewAttribute(types.AttributeKeyRequester, requester.String()),
			sdk.NewAttribute(types.AttributeKeyAmount, requestedCoins.String()),
		),
	)

	return &types.MsgRequestResponse{}, nil
}
