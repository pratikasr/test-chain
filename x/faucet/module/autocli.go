package faucet

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	modulev1 "testchain/api/testchain/faucet"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: modulev1.Query_ServiceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod:      "RequestsByAddress",
					Use:            "requests [address]",
					Short:          "Query requests made by an address",
					Long:           "Query all requests made by a specific address, including total received and request history",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "address"}},
				},
				{
					RpcMethod: "FaucetBalance",
					Use:       "balance",
					Short:     "Query the balance of the faucet module account",
					Long:      "Query the current balance of the faucet module account in the default denom",
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              modulev1.Msg_ServiceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "Request",
					Use:            "request [amount]",
					Short:          "Request tokens from the faucet",
					Long:           "Request tokens from the faucet. The amount is in u stake (micro stake). Example: request 1000000 (for 1 stake)",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"}},
				},
				{
					RpcMethod:      "FundFaucet",
					Use:            "fund-faucet [amount]",
					Short:          "Fund the faucet module account",
					Long:           "Send tokens to the faucet module account. Example: fund-faucet 1000000stake",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"}},
				},
			},
		},
	}
}
