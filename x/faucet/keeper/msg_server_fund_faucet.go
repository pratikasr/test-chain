package keeper

import (
	"context"

	"testchain/x/faucet/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) FundFaucet(goCtx context.Context, msg *types.MsgFundFaucet) (*types.MsgFundFaucetResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Validate sender
	funder, err := sdk.AccAddressFromBech32(msg.Funder)
	if err != nil {
		return nil, err
	}

	// Send coins from account to module
	err = k.bankKeeper.SendCoinsFromAccountToModule(ctx, funder, types.ModuleName, sdk.Coins{msg.Amount})
	if err != nil {
		return nil, err
	}

	return &types.MsgFundFaucetResponse{}, nil
}
