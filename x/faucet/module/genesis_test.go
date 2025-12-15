package faucet_test

import (
	"testing"

	keepertest "testchain/testutil/keeper"
	"testchain/testutil/nullify"
	"testchain/testutil/sample"
	faucet "testchain/x/faucet/module"
	"testchain/x/faucet/types"

	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx, _, _ := keepertest.FaucetKeeper(t)
	faucet.InitGenesis(ctx, k, genesisState)
	got := faucet.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	// this line is used by starport scaffolding # genesis/test/assert
}

func TestGenesis_ExportSorting(t *testing.T) {
	k, ctx, _, _ := keepertest.FaucetKeeper(t)

	// use valid bech32 addresses to avoid decode panic
	addrA := sample.AccAddress()
	addrB := sample.AccAddress()

	// ensure deterministic ordering for assertions
	expected := []string{addrA, addrB}
	if expected[0] > expected[1] {
		expected[0], expected[1] = expected[1], expected[0]
	}

	stateA := types.AddressState{
		TotalReceived: 5,
		Requests: []types.RequestRecord{
			{Amount: 5, Height: 10},
		},
	}
	stateB := types.AddressState{
		TotalReceived: 3,
		Requests: []types.RequestRecord{
			{Amount: 1, Height: 5},
			{Amount: 2, Height: 6},
		},
	}

	genesisState := types.GenesisState{
		Params: types.DefaultParams(),
		AddressStates: []types.GenesisAddressState{
			{Address: addrB, State: stateB},
			{Address: addrA, State: stateA},
		},
	}

	faucet.InitGenesis(ctx, k, genesisState)

	exported := faucet.ExportGenesis(ctx, k)
	require.Len(t, exported.AddressStates, 2)

	// Expect addresses sorted ascending
	require.Equal(t, expected[0], exported.AddressStates[0].Address)
	require.Equal(t, expected[1], exported.AddressStates[1].Address)
	if exported.AddressStates[0].Address == addrA {
		require.Equal(t, stateA, exported.AddressStates[0].State)
		require.Equal(t, stateB, exported.AddressStates[1].State)
	} else {
		require.Equal(t, stateB, exported.AddressStates[0].State)
		require.Equal(t, stateA, exported.AddressStates[1].State)
	}
}
