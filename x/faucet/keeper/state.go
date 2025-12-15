package keeper

import (
	"context"

	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"testchain/x/faucet/types"
)

// GetAddressState returns the address state for a given address
func (k Keeper) GetAddressState(ctx context.Context, address sdk.AccAddress) types.AddressState {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	key := types.GetAddressStateKey(address)
	bz := store.Get(key)
	if bz == nil {
		return types.AddressState{
			TotalReceived: 0,
			Requests:      []types.RequestRecord{},
		}
	}

	var state types.AddressState
	k.cdc.MustUnmarshal(bz, &state)
	return state
}

// SetAddressState sets the address state for a given address
func (k Keeper) SetAddressState(ctx context.Context, address sdk.AccAddress, state types.AddressState) {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	key := types.GetAddressStateKey(address)
	bz := k.cdc.MustMarshal(&state)
	store.Set(key, bz)
}

// RecordRequest records a request for an address with the current block height
func (k Keeper) RecordRequest(ctx context.Context, address sdk.AccAddress, amount uint64) {
	state := k.GetAddressState(ctx, address)
	state.TotalReceived += amount

	// Get current block height
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := sdkCtx.BlockHeight()

	// Add new request record
	state.Requests = append(state.Requests, types.RequestRecord{
		Amount: amount,
		Height: height,
	})

	k.SetAddressState(ctx, address, state)
}

// GetAllAddressStates returns all address states (for genesis export)
func (k Keeper) GetAllAddressStates(ctx context.Context) []types.GenesisAddressState {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	iterator := store.Iterator(types.AddressStateKeyPrefix, append(types.AddressStateKeyPrefix, 0xFF))
	defer iterator.Close()

	var addressStates []types.GenesisAddressState
	for ; iterator.Valid(); iterator.Next() {
		var state types.AddressState
		k.cdc.MustUnmarshal(iterator.Value(), &state)

		// Extract address from key (remove prefix)
		addressBytes := iterator.Key()[len(types.AddressStateKeyPrefix):]
		address := sdk.AccAddress(addressBytes)

		addressStates = append(addressStates, types.GenesisAddressState{
			Address: address.String(),
			State:   state,
		})
	}

	return addressStates
}
