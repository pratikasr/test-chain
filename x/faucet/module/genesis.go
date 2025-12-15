package faucet

import (
	"sort"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func InitGenesis(ctx sdk.Context, k keeper.Keeper, genState types.GenesisState) {
	// this line is used by starport scaffolding # genesis/module/init
	if err := k.SetParams(ctx, genState.Params); err != nil {
		panic(err)
	}

	// Initialize address states
	for _, addrState := range genState.AddressStates {
		address, err := sdk.AccAddressFromBech32(addrState.Address)
		if err != nil {
			panic(err)
		}
		k.SetAddressState(ctx, address, addrState.State)
	}
}

// ExportGenesis returns the module's exported genesis.
func ExportGenesis(ctx sdk.Context, k keeper.Keeper) *types.GenesisState {
	genesis := types.DefaultGenesis()
	genesis.Params = k.GetParams(ctx)

	// Export address states with deterministic sorting
	addressStates := k.GetAllAddressStates(ctx)

	// Sort addresses alphabetically for deterministic export
	sort.Slice(addressStates, func(i, j int) bool {
		return addressStates[i].Address < addressStates[j].Address
	})

	genesis.AddressStates = addressStates

	// this line is used by starport scaffolding # genesis/module/export

	return genesis
}
