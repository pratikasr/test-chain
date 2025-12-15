# Testchain Setup and Usage Guide

This guide provides step-by-step instructions for setting up and testing the Testchain blockchain with the faucet module.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Building the Binary](#building-the-binary)
3. [Initializing the Chain](#initializing-the-chain)
4. [Testing the Faucet Module](#testing-the-faucet-module)
5. [Command Reference](#command-reference)
6. [Module Parameters](#module-parameters)

## Prerequisites

- Go 1.25 or higher installed
- Make installed
- Basic understanding of Cosmos SDK commands

## Building the Binary

First, build and install the `testchaind` binary:

```bash
make install
```


## Initializing the Chain

We provide an automated setup script that handles all initialization steps. Alternatively, you can initialize manually.

### Automated Setup (Recommended)

Run the setup script:

```bash
./scripts/setup_validator.sh
```

**What the script does:**
1. Initializes the chain with chain ID `testchain-local-1`
2. Creates a validator key named `validator`
3. Adds a genesis account with 1,000,000,000,000,000,000,000 stake tokens
4. Creates a genesis transaction (gentx) for the validator
5. Configures minimum gas prices (0.25stake)
6. Updates governance parameters for faster testing (100s voting/deposit periods)
7. Enables API, Swagger, and CORS
8. Collects genesis transactions
9. Validates the genesis file
10. Starts the chain

**Expected Output:**
```
2025-12-15 15:47:40 - Starting Testchain validator setup...
2025-12-15 15:47:40 - Initializing the chain...
2025-12-15 15:47:41 - Adding validator key...
- address: zig1...
  name: validator
  ...
2025-12-15 15:47:41 - Adding genesis account...
2025-12-15 15:47:42 - Creating genesis transaction...
2025-12-15 15:47:43 - Updating minimum gas prices...
2025-12-15 15:47:43 - Updating governance parameters in genesis.json...
2025-12-15 15:47:43 - Updating API and CORS settings...
2025-12-15 15:47:43 - Collecting genesis transactions...
2025-12-15 15:47:44 - Validating genesis file...
2025-12-15 15:47:44 - Validator Node ID: ...
2025-12-15 15:47:44 - Starting the validator...
```

The chain will start producing blocks. You'll see logs indicating block production.


**Note:** In a new terminal window, you can run commands while the chain is running.

## Testing the Faucet Module

The faucet module allows users to request tokens from a module account. Before requesting tokens, the faucet must be funded.

### Step 1: Check Faucet Balance

First, check the current balance of the faucet module account:

```bash
testchaind query faucet balance
```

**Expected Result:**
```json
{
  "balance": {
    "denom": "stake",
    "amount": "0"
  }
}
```

Initially, the balance will be 0.

### Step 2: Fund the Faucet

Fund the faucet module account by sending tokens to it:

```bash
testchaind tx faucet fund-faucet 10000000stake \
    --from validator \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Verify Funding:**
```bash
testchaind query faucet balance
```

**Expected Result:**
```json
{
  "balance": {
    "denom": "stake",
    "amount": "10000000"
  }
}
```

### Step 3: Create a requester account and fund it

Create a new account that will request from the faucet:

```bash
testchaind keys add requester --keyring-backend test
```

Fund the requester account from the validator:

```bash
testchaind tx bank send validator $(testchaind keys show requester -a --keyring-backend test) 1000000stake \
    --from validator \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Verify requester balance:**

```bash
testchaind query bank balances $(testchaind keys show requester -a --keyring-backend test)
```

**Expected Result:**
```json
{
  "balances": [
    {
      "denom": "stake",
      "amount": "1000000"
    }
  ]
}
```

### Step 4: Request Tokens from Faucet

Request tokens from the faucet using the new requester account:

```bash
testchaind tx faucet request 1000000 \
    --from requester \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Verify Request:**
Check the requester account balance:

```bash
testchaind query bank balances $(testchaind keys show requester -a --keyring-backend test)
```

**Expected Result (approximately):**
```json
{
  "balances": [
    {
      "denom": "stake",
      "amount": "2000000"
    }
  ]
}
```

### Step 5: Query Requests by Address

Query all requests made by an address:

```bash
testchaind query faucet requests $(testchaind keys show requester -a --keyring-backend test)
```

**Expected Result:**
```json
{
  "state": {
    "total_received": "1000000",
    "requests": [
      {
        "amount": "1000000",
        "height": "123"
      }
    ]
  }
}
```

**Field Explanations:**
- `total_received`: Total amount of tokens received by this address from the faucet (cumulative)
- `requests`: Array of all requests made by this address
  - `amount`: Amount requested in this specific request
  - `height`: Block height when the request was made

### Step 6: Make Multiple Requests

Make additional requests to see the history accumulate:

```bash
# Second request
testchaind tx faucet request 500000 \
    --from requester \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y

# Third request
testchaind tx faucet request 300000 \
    --from requester \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Query Again:**
```bash
testchaind query faucet requests $(testchaind keys show requester -a --keyring-backend test)
```

**Expected Result:**
```json
{
  "state": {
    "total_received": "1800000",
    "requests": [
      {
        "amount": "1000000",
        "height": "123"
      },
      {
        "amount": "500000",
        "height": "125"
      },
      {
        "amount": "300000",
        "height": "127"
      }
    ]
  }
}
```

Notice that `total_received` is the sum of all requests (1,000,000 + 500,000 + 300,000 = 1,800,000).

## Command Reference

### Transaction Commands

#### Fund Faucet
```bash
testchaind tx faucet fund-faucet <amount> \
    --from <key-name> \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Purpose:** Send tokens to the faucet module account.

**Parameters:**
- `<amount>`: Amount with denom (e.g., `10000000stake`)
- `<key-name>`: Name of the key sending tokens

**Example:**
```bash
testchaind tx faucet fund-faucet 10000000stake --from validator --keyring-backend test --chain-id testchain-local-1 -y
```

#### Request Tokens
```bash
testchaind tx faucet request <amount> \
    --from <key-name> \
    --keyring-backend test \
    --chain-id testchain-local-1 \
    -y
```

**Purpose:** Request tokens from the faucet. The amount is in u stake (micro stake).

**Parameters:**
- `<amount>`: Amount in u stake (e.g., `1000000` = 1 stake)
- `<key-name>`: Name of the key requesting tokens

**Limits:**
- `maxPerRequest`: Maximum amount per single request (default: 1,000,000 u stake = 1 stake)
- `maxPerAddress`: Maximum total amount an address can receive (default: 10,000,000 u stake = 10 stake)

**Example:**
```bash
testchaind tx faucet request 1000000 --from requester --keyring-backend test --chain-id testchain-local-1 -y
```

**Error Cases:**

1. **Exceeds max per request:**
```bash
testchaind tx faucet request 2000000 --from requester --keyring-backend test --chain-id testchain-local-1 -y
```

**Expected Error:**
```
Error: request amount exceeds max per request limit
```

2. **Exceeds max per address:**
After requesting 10,000,000 u stake, try:
```bash
testchaind tx faucet request 1000000 --from requester --keyring-backend test --chain-id testchain-local-1 -y
```

**Expected Error:**
```
Error: request would exceed max per address limit
```

3. **Insufficient faucet balance:**
If faucet balance is less than requested amount:
```bash
testchaind tx faucet request 50000000 --from requester --keyring-backend test --chain-id testchain-local-1 -y
```

**Expected Error:**
```
Error: faucet module account has insufficient balance
```

### Query Commands

#### Query Faucet Balance
```bash
testchaind query faucet balance
```

**Purpose:** Get the current balance of the faucet module account.

**Expected Result:**
```json
{
  "balance": {
    "denom": "stake",
    "amount": "10000000"
  }
}
```

#### Query Requests by Address
```bash
testchaind query faucet requests <address>
```

**Purpose:** Get all requests made by a specific address, including total received and request history.

**Parameters:**
- `<address>`: Bech32 address (e.g., `zig1...`)

**Example:**
```bash
testchaind query faucet requests $(testchaind keys show requester -a --keyring-backend test)
```

**Expected Result:**
```json
{
  "state": {
    "total_received": "1800000",
    "requests": [
      {
        "amount": "1000000",
        "height": "123"
      },
      {
        "amount": "500000",
        "height": "125"
      },
      {
        "amount": "300000",
        "height": "127"
      }
    ]
  }
}
```

#### Query Faucet Parameters
```bash
testchaind query faucet params
```

**Purpose:** Get the current faucet module parameters.

**Expected Result:**
```json
{
  "params": {
    "maxPerAddress": "10000000",
    "maxPerRequest": "1000000",
    "running": false
  }
}
```

**Parameter Explanations:**
- `maxPerAddress`: Maximum total amount (in u stake) an address can receive from the faucet across all time
- `maxPerRequest`: Maximum amount (in u stake) that can be requested in a single transaction
- `running`: Whether the faucet is currently running (can be toggled via governance)

### Utility Commands

#### Get Address from Key
```bash
testchaind keys show <key-name> -a --keyring-backend test
```

**Purpose:** Get the Bech32 address for a key.

**Example:**
```bash
testchaind keys show requester -a --keyring-backend test
```

#### Check Account Balance
```bash
testchaind query bank balances <address>
```

**Purpose:** Check the balance of any account.

**Example:**
```bash
testchaind query bank balances $(testchaind keys show requester -a --keyring-backend test)
```

## Module Parameters

The faucet module has the following default parameters:

- `maxPerRequest`: 1,000,000 stake 
- `maxPerAddress`: 10,000,000 stake 
- `running`: false (can be enabled via governance)

These parameters can be modified via governance proposals using the `MsgUpdateParams` message.

### Governance: Updating Faucet Parameters

A sample governance proposal file `faucet_params_proposal.json` is provided in the project root. It updates the faucet params via `MsgUpdateParams`.

**1. Inspect the proposal file**

```bash
cat faucet_params_proposal.json
```

Example contents:

```json
{
  "messages": [
    {
      "@type": "/testchain.faucet.MsgUpdateParams",
      "authority": "zig10d07y265gmmuvt4z0w9aw880jnsr700jmgkh5m",
      "params": {
        "maxPerAddress": "20000000",
        "maxPerRequest": "2000000"
      }
    }
  ],
  "metadata": "",
  "deposit": "10000000stake",
  "title": "Update faucet params",
  "summary": "Increase faucet limits to 2 stake per request and 20 stake per address."
}
```

**2. Submit the proposal (from the validator account)**

```bash
testchaind tx gov submit-proposal faucet_params_proposal.json \
  --from validator \
  --keyring-backend test \
  --chain-id testchain-local-1 \
  -y
```

**3. Vote on the proposal**

```bash
testchaind tx gov vote 1 yes \
  --from validator \
  --keyring-backend test \
  --chain-id testchain-local-1 \
  -y
```

**4. Wait for the (short) voting period to finish (~100 seconds as configured in genesis)**

**5. Verify the proposal status**

```bash
testchaind query gov proposal 1
```

You should see the status as `PROPOSAL_STATUS_PASSED`.

**6. Verify updated faucet params**

```bash
testchaind query faucet params
```

Expected updated values:

```json
{
  "params": {
    "maxPerAddress": "20000000",
    "maxPerRequest": "2000000"
  }
}
```
