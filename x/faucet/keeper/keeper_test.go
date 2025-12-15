package keeper_test

import (
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	keepertest "testchain/testutil/keeper"
	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

func TestMsgRequest_Success(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	// Setup: Create requester
	requester := sdk.AccAddress("requester123456789")
	amount := uint64(1_000_000) // 1 stake

	msg := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount,
	}

	resp, err := ms.Request(ctx, msg)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Verify balance was transferred
	requesterBal := mockBank.GetBalance(ctx, requester, sdk.DefaultBondDenom)
	require.Equal(t, amount, requesterBal.Amount.Uint64())

	// Verify state was recorded
	state := k.GetAddressState(ctx, requester)
	require.Equal(t, amount, state.TotalReceived)
	require.Len(t, state.Requests, 1)
	require.Equal(t, amount, state.Requests[0].Amount)
}

func TestMsgRequest_ExceedsMaxPerRequest(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	requester := sdk.AccAddress("requester123456789")
	params := k.GetParams(ctx)
	amount := params.MaxPerRequest + 1 // Exceeds limit

	msg := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount,
	}

	_, err := ms.Request(ctx, msg)
	require.ErrorIs(t, err, types.ErrExceedsMaxPerRequest)
}

func TestMsgRequest_ExceedsMaxPerAddress(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	requester := sdk.AccAddress("requester123456789")
	params := k.GetParams(ctx)

	// Make multiple requests that together approach the limit
	// Request amounts that are within max_per_request but together exceed max_per_address
	numRequests := int(params.MaxPerAddress/params.MaxPerRequest) + 1
	for i := 0; i < numRequests-1; i++ {
		msg := &types.MsgRequest{
			Creator: requester.String(),
			Amount:  params.MaxPerRequest,
		}
		_, err := ms.Request(ctx, msg)
		require.NoError(t, err)
		ctx = ctx.WithBlockHeight(ctx.BlockHeight() + 1)
	}

	// Final request: Should exceed max per address
	msg := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  params.MaxPerRequest,
	}
	_, err := ms.Request(ctx, msg)
	require.ErrorIs(t, err, types.ErrExceedsMaxPerAddress)
}

func TestMsgRequest_InsufficientFaucetBalance(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Faucet module account has no balance
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(0))))

	requester := sdk.AccAddress("requester123456789")
	amount := uint64(1_000_000)

	msg := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount,
	}

	_, err := ms.Request(ctx, msg)
	require.ErrorIs(t, err, types.ErrInsufficientFaucetBalance)
}

func TestMsgFundFaucet_Success(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Funder has balance
	funder := sdk.AccAddress("funder123456789")
	fundAmount := sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(10_000_000))
	mockBank.SetBalance(funder, sdk.NewCoins(fundAmount))

	// Get initial module balance
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	initialBal := mockBank.GetBalance(ctx, moduleAddr, sdk.DefaultBondDenom)

	msg := &types.MsgFundFaucet{
		Funder: funder.String(),
		Amount: fundAmount,
	}

	resp, err := ms.FundFaucet(ctx, msg)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Verify balance was transferred (initial + new)
	moduleBal := mockBank.GetBalance(ctx, moduleAddr, sdk.DefaultBondDenom)
	expectedBal := initialBal.Amount.Add(fundAmount.Amount)
	require.Equal(t, expectedBal, moduleBal.Amount)
}

func TestMsgFundFaucet_InsufficientBalance(t *testing.T) {
	k, ctx, mockBank, _ := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Funder has no balance
	funder := sdk.AccAddress("funder123456789")
	mockBank.SetBalance(funder, sdk.NewCoins())

	fundAmount := sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(10_000_000))
	msg := &types.MsgFundFaucet{
		Funder: funder.String(),
		Amount: fundAmount,
	}

	_, err := ms.FundFaucet(ctx, msg)
	require.Error(t, err)
}

func TestQueryRequestsByAddress(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	requester := sdk.AccAddress("requester123456789")

	// Make multiple requests
	amount1 := uint64(500_000)
	amount2 := uint64(300_000)

	// Record requests manually (simulating what happens in handler)
	k.RecordRequest(ctx, requester, amount1)
	ctx = ctx.WithBlockHeight(ctx.BlockHeight() + 1)
	k.RecordRequest(ctx, requester, amount2)

	// Query requests
	req := &types.QueryRequestsByAddressRequest{
		Address: requester.String(),
	}
	resp, err := k.RequestsByAddress(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	state := resp.State
	require.Equal(t, amount1+amount2, state.TotalReceived)
	require.Len(t, state.Requests, 2)
	require.Equal(t, amount1, state.Requests[0].Amount)
	require.Equal(t, amount2, state.Requests[1].Amount)
}

func TestQueryFaucetBalance(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	expectedBalance := sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(50_000_000))
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(expectedBalance))

	req := &types.QueryFaucetBalanceRequest{}
	resp, err := k.FaucetBalance(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, expectedBalance, resp.Balance)
}

func TestMultipleRequestsFromSameAddress(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: Fund faucet module account
	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	requester := sdk.AccAddress("requester123456789")

	// Make multiple requests
	amount1 := uint64(500_000)
	amount2 := uint64(300_000)
	amount3 := uint64(200_000)

	msg1 := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount1,
	}
	_, err := ms.Request(ctx, msg1)
	require.NoError(t, err)

	ctx = ctx.WithBlockHeight(ctx.BlockHeight() + 1)
	msg2 := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount2,
	}
	_, err = ms.Request(ctx, msg2)
	require.NoError(t, err)

	ctx = ctx.WithBlockHeight(ctx.BlockHeight() + 1)
	msg3 := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  amount3,
	}
	_, err = ms.Request(ctx, msg3)
	require.NoError(t, err)

	// Verify state
	state := k.GetAddressState(ctx, requester)
	require.Equal(t, amount1+amount2+amount3, state.TotalReceived)
	require.Len(t, state.Requests, 3)

	// Verify balances
	requesterBal := mockBank.GetBalance(ctx, requester, sdk.DefaultBondDenom)
	require.Equal(t, amount1+amount2+amount3, requesterBal.Amount.Uint64())
}

func TestRecordRequestStoresHeight(t *testing.T) {
	k, ctx, _, _ := keepertest.FaucetKeeper(t)
	requester := sdk.AccAddress("requester123456789")

	ctx = ctx.WithBlockHeight(10)
	k.RecordRequest(ctx, requester, 1)

	ctx = ctx.WithBlockHeight(20)
	k.RecordRequest(ctx, requester, 2)

	state := k.GetAddressState(ctx, requester)
	require.Equal(t, uint64(3), state.TotalReceived)
	require.Len(t, state.Requests, 2)
	require.Equal(t, int64(10), state.Requests[0].Height)
	require.Equal(t, int64(20), state.Requests[1].Height)
}

func TestMsgRequest_EmitsEvent(t *testing.T) {
	k, ctx, mockBank, mockAccount := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	moduleAddr := mockAccount.GetModuleAddress(types.ModuleName)
	mockBank.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	requester := sdk.AccAddress("requester123456789")
	msg := &types.MsgRequest{
		Creator: requester.String(),
		Amount:  1_000_000,
	}

	_, err := ms.Request(ctx, msg)
	require.NoError(t, err)

	events := ctx.EventManager().Events()
	require.NotEmpty(t, events)
	found := false
	for _, ev := range events {
		if ev.Type == types.EventTypeRequest {
			found = true
			break
		}
	}
	require.True(t, found)
}
