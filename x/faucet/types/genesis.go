package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// this line is used by starport scaffolding # genesis/types/import

// DefaultIndex is the default global index
const DefaultIndex uint64 = 1

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		// this line is used by starport scaffolding # genesis/types/default
		Params:        DefaultParams(),
		AddressStates: []GenesisAddressState{},
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	// this line is used by starport scaffolding # genesis/types/validate

	if err := gs.Params.Validate(); err != nil {
		return err
	}

	// Validate address states
	for _, addrState := range gs.AddressStates {
		if addrState.Address == "" {
			return fmt.Errorf("address cannot be empty in genesis address state")
		}
		// Validate address format
		if _, err := sdk.AccAddressFromBech32(addrState.Address); err != nil {
			return fmt.Errorf("invalid address %s in genesis: %w", addrState.Address, err)
		}
	}

	return nil
}
