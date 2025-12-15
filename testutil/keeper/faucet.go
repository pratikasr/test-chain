package keeper

import (
	"context"
	"fmt"
	"testing"

	"cosmossdk.io/log"
	"cosmossdk.io/math"
	"cosmossdk.io/store"
	"cosmossdk.io/store/metrics"
	storetypes "cosmossdk.io/store/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	"github.com/stretchr/testify/require"

	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

// MockBankKeeper is a mock implementation of types.BankKeeper for testing
type MockBankKeeper struct {
	balances map[string]sdk.Coins // address -> balances
	errors   map[string]error     // method -> error to return
}

func NewMockBankKeeper() *MockBankKeeper {
	return &MockBankKeeper{
		balances: make(map[string]sdk.Coins),
		errors:   make(map[string]error),
	}
}

func (m *MockBankKeeper) SetBalance(addr sdk.AccAddress, coins sdk.Coins) {
	m.balances[addr.String()] = coins
}

func (m *MockBankKeeper) SetError(method string, err error) {
	m.errors[method] = err
}

func (m *MockBankKeeper) SpendableCoins(ctx context.Context, addr sdk.AccAddress) sdk.Coins {
	if err := m.errors["SpendableCoins"]; err != nil {
		panic(err)
	}
	return m.balances[addr.String()]
}

func (m *MockBankKeeper) SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error {
	if err := m.errors["SendCoinsFromModuleToAccount"]; err != nil {
		return err
	}
	moduleAddr := authtypes.NewModuleAddress(senderModule)
	moduleBal := m.balances[moduleAddr.String()]
	if moduleBal.IsAllLT(amt) {
		return types.ErrInsufficientFaucetBalance
	}
	m.balances[moduleAddr.String()] = moduleBal.Sub(amt...)
	m.balances[recipientAddr.String()] = m.balances[recipientAddr.String()].Add(amt...)
	return nil
}

func (m *MockBankKeeper) SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error {
	if err := m.errors["SendCoinsFromAccountToModule"]; err != nil {
		return err
	}
	senderBal := m.balances[senderAddr.String()]
	if senderBal.IsAllLT(amt) {
		return fmt.Errorf("insufficient funds: %s < %s", senderBal, amt)
	}
	m.balances[senderAddr.String()] = senderBal.Sub(amt...)
	moduleAddr := authtypes.NewModuleAddress(recipientModule)
	m.balances[moduleAddr.String()] = m.balances[moduleAddr.String()].Add(amt...)
	return nil
}

func (m *MockBankKeeper) GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin {
	if err := m.errors["GetBalance"]; err != nil {
		panic(err)
	}
	coins := m.balances[addr.String()]
	amount := coins.AmountOf(denom)
	return sdk.NewCoin(denom, amount)
}

// MockAccountKeeper is a mock implementation of types.AccountKeeper for testing
type MockAccountKeeper struct {
	moduleAddresses map[string]sdk.AccAddress
}

func NewMockAccountKeeper() *MockAccountKeeper {
	return &MockAccountKeeper{
		moduleAddresses: make(map[string]sdk.AccAddress),
	}
}

func (m *MockAccountKeeper) GetAccount(ctx context.Context, addr sdk.AccAddress) sdk.AccountI {
	return nil // Not used in faucet module
}

func (m *MockAccountKeeper) GetModuleAddress(moduleName string) sdk.AccAddress {
	if addr, ok := m.moduleAddresses[moduleName]; ok {
		return addr
	}
	addr := authtypes.NewModuleAddress(moduleName)
	m.moduleAddresses[moduleName] = addr
	return addr
}

func FaucetKeeper(t testing.TB) (keeper.Keeper, sdk.Context, *MockBankKeeper, *MockAccountKeeper) {
	storeKey := storetypes.NewKVStoreKey(types.StoreKey)

	db := dbm.NewMemDB()
	stateStore := store.NewCommitMultiStore(db, log.NewNopLogger(), metrics.NewNoOpMetrics())
	stateStore.MountStoreWithDB(storeKey, storetypes.StoreTypeIAVL, db)
	require.NoError(t, stateStore.LoadLatestVersion())

	registry := codectypes.NewInterfaceRegistry()
	cdc := codec.NewProtoCodec(registry)
	authority := authtypes.NewModuleAddress(govtypes.ModuleName)

	mockBankKeeper := NewMockBankKeeper()
	mockAccountKeeper := NewMockAccountKeeper()

	// Initialize module account with some balance
	moduleAddr := mockAccountKeeper.GetModuleAddress(types.ModuleName)
	mockBankKeeper.SetBalance(moduleAddr, sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(100_000_000))))

	k := keeper.NewKeeper(
		cdc,
		runtime.NewKVStoreService(storeKey),
		log.NewNopLogger(),
		authority.String(),
		mockBankKeeper,
		mockAccountKeeper,
	)

	ctx := sdk.NewContext(stateStore, cmtproto.Header{}, false, log.NewNopLogger())

	// Initialize params
	if err := k.SetParams(ctx, types.DefaultParams()); err != nil {
		panic(err)
	}

	return k, ctx, mockBankKeeper, mockAccountKeeper
}
