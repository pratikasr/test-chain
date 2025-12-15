package types

// DONTCOVER

import (
	sdkerrors "cosmossdk.io/errors"
)

// x/faucet module sentinel errors
var (
	ErrInvalidSigner             = sdkerrors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
	ErrExceedsMaxPerRequest      = sdkerrors.Register(ModuleName, 1101, "request amount exceeds max per request limit")
	ErrExceedsMaxPerAddress      = sdkerrors.Register(ModuleName, 1102, "request would exceed max per address limit")
	ErrInsufficientFaucetBalance = sdkerrors.Register(ModuleName, 1103, "faucet module account has insufficient balance")
)
