package types

import (
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"testchain/testutil/sample"
)

func TestParams_Validate(t *testing.T) {
	tests := []struct {
		name    string
		params  Params
		wantErr bool
	}{
		{
			name: "valid params",
			params: Params{
				MaxPerAddress: 10_000_000,
				MaxPerRequest: 1_000_000,
				Running:       true,
			},
			wantErr: false,
		},
		{
			name: "valid params with false running",
			params: Params{
				MaxPerAddress: 10_000_000,
				MaxPerRequest: 1_000_000,
				Running:       false,
			},
			wantErr: false,
		},
		{
			name: "zero max per address",
			params: Params{
				MaxPerAddress: 0,
				MaxPerRequest: 1_000_000,
				Running:       true,
			},
			wantErr: true,
		},
		{
			name: "zero max per request",
			params: Params{
				MaxPerAddress: 10_000_000,
				MaxPerRequest: 0,
				Running:       true,
			},
			wantErr: true,
		},
		{
			name: "both zero",
			params: Params{
				MaxPerAddress: 0,
				MaxPerRequest: 0,
				Running:       true,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestMsgFundFaucet_ValidateBasic(t *testing.T) {
	tests := []struct {
		name string
		msg  MsgFundFaucet
		err  error
	}{
		{
			name: "invalid address",
			msg: MsgFundFaucet{
				Funder: "invalid_address",
				Amount: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(1000000)),
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			name: "zero amount",
			msg: MsgFundFaucet{
				Funder: sample.AccAddress(),
				Amount: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(0)),
			},
			err: sdkerrors.ErrInvalidCoins,
		},
		{
			name: "negative amount",
			msg: MsgFundFaucet{
				Funder: sample.AccAddress(),
				Amount: sdk.Coin{Denom: sdk.DefaultBondDenom, Amount: math.NewInt(-1)},
			},
			err: sdkerrors.ErrInvalidCoins,
		},
		{
			name: "valid message",
			msg: MsgFundFaucet{
				Funder: sample.AccAddress(),
				Amount: sdk.NewCoin(sdk.DefaultBondDenom, math.NewInt(1000000)),
			},
			err: nil,
		},
		{
			name: "valid message with different denom",
			msg: MsgFundFaucet{
				Funder: sample.AccAddress(),
				Amount: sdk.NewCoin("uatom", math.NewInt(1000000)),
			},
			err: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.ValidateBasic()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
		})
	}
}
