package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	// ModuleName defines the module name
	ModuleName = "faucet"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_faucet"
)

var (
	ParamsKey = []byte("p_faucet")

	// AddressStateKeyPrefix is the prefix for storing address states
	AddressStateKeyPrefix = []byte("address_state:")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

// GetAddressStateKey returns the key for storing an address state
func GetAddressStateKey(address sdk.AccAddress) []byte {
	return append(AddressStateKeyPrefix, address.Bytes()...)
}
