package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgFundFaucet{}

func NewMsgFundFaucet(funder string, amount sdk.Coin) *MsgFundFaucet {
	return &MsgFundFaucet{
		Funder: funder,
		Amount: amount,
	}
}

func (msg *MsgFundFaucet) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Funder)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid funder address (%s)", err)
	}
	if !msg.Amount.IsValid() {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidCoins, "invalid amount: %s", msg.Amount)
	}
	if msg.Amount.IsZero() {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidCoins, "amount must be greater than zero")
	}
	return nil
}

func (msg *MsgFundFaucet) GetSigners() []sdk.AccAddress {
	funder, err := sdk.AccAddressFromBech32(msg.Funder)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{funder}
}
