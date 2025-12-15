package types

import (
	"testing"

	"testchain/testutil/sample"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"
)

func TestMsgRequest_ValidateBasic(t *testing.T) {
	tests := []struct {
		name string
		msg  MsgRequest
		err  error
	}{
		{
			name: "invalid address",
			msg: MsgRequest{
				Creator: "invalid_address",
				Amount:  1000000,
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			name: "zero amount",
			msg: MsgRequest{
				Creator: sample.AccAddress(),
				Amount:  0,
			},
			err: sdkerrors.ErrInvalidRequest,
		},
		{
			name: "valid message",
			msg: MsgRequest{
				Creator: sample.AccAddress(),
				Amount:  1000000,
			},
			err: nil,
		},
		{
			name: "valid message with large amount",
			msg: MsgRequest{
				Creator: sample.AccAddress(),
				Amount:  10000000,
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
