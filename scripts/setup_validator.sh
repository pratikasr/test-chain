#!/bin/bash

set -e

# Function to log messages
log() {
    echo "$(date '+%Y-%m-%d %H:%M:%S') - $1"
}

# Detect if running on macOS or Linux
if [[ "$OSTYPE" == "darwin"* ]]; then
  SED_CMD="sed -i ''"
else
  SED_CMD="sed -i"
fi

# Variables
CHAIN_ID="testchain-local-1"
MONIKER="validator"
BINARY="testchaind"
HOME_DIR="$HOME/.testchain"
GENESIS_JSON_PATH="$HOME_DIR/config/genesis.json"
APP_TOML_PATH="$HOME_DIR/config/app.toml"
CONFIG_TOML_PATH="$HOME_DIR/config/config.toml"
VALIDATOR_NAME="validator"
VALIDATOR_AMOUNT="1000000000000000000000stake"
GENTX_AMOUNT="1000000000stake"

log "Starting Testchain validator setup..."

# Initialize the chain
log "Initializing the chain..."
$BINARY init $MONIKER --chain-id $CHAIN_ID
if [ $? -ne 0 ]; then
    log "Error: Failed to initialize the chain."
    exit 1
fi

# Add a validator key
log "Adding validator key..."
$BINARY keys add $VALIDATOR_NAME --keyring-backend test
if [ $? -ne 0 ]; then
    log "Error: Failed to add validator key."
    exit 1
fi

# Add genesis account
log "Adding genesis account..."
$BINARY genesis add-genesis-account $VALIDATOR_NAME $VALIDATOR_AMOUNT --keyring-backend test
if [ $? -ne 0 ]; then
    log "Error: Failed to add genesis account."
    exit 1
fi

# Create gentx
log "Creating genesis transaction..."
$BINARY genesis gentx $VALIDATOR_NAME $GENTX_AMOUNT \
    --chain-id $CHAIN_ID \
    --moniker $MONIKER \
    --commission-rate "0.10" \
    --commission-max-rate "0.20" \
    --commission-max-change-rate "0.01" \
    --min-self-delegation "1" \
    --keyring-backend test
if [ $? -ne 0 ]; then
    log "Error: Failed to create genesis transaction."
    exit 1
fi

# Update minimum-gas-prices in app.toml
# Set to 0 stake so that transactions can be sent with zero fees during local testing.
log "Updating minimum gas prices..."
$SED_CMD 's/^minimum-gas-prices = ""/minimum-gas-prices = "0stake"/' "$APP_TOML_PATH"

# Update governance params in genesis.json for faster testing
log "Updating governance parameters in genesis.json..."
$SED_CMD 's/"max_deposit_period": ".*"/"max_deposit_period": "100s"/' "$GENESIS_JSON_PATH"
$SED_CMD 's/"voting_period": ".*"/"voting_period": "100s"/' "$GENESIS_JSON_PATH"
$SED_CMD 's/"expedited_voting_period": ".*"/"expedited_voting_period": "90s"/' "$GENESIS_JSON_PATH"

# Enable API and CORS
log "Updating API and CORS settings..."
$SED_CMD 's/enable = false/enable = true/' "$APP_TOML_PATH"
$SED_CMD 's/swagger = false/swagger = true/' "$APP_TOML_PATH"
$SED_CMD 's/enabled-unsafe-cors = false/enabled-unsafe-cors = true/' "$APP_TOML_PATH"
$SED_CMD 's/cors_allowed_origins = \[\]/cors_allowed_origins = \["*"\]/' "$CONFIG_TOML_PATH"

# Collect genesis transactions
log "Collecting genesis transactions..."
$BINARY genesis collect-gentxs
if [ $? -ne 0 ]; then
    log "Error: Failed to collect genesis transactions."
    exit 1
fi

# Validate genesis file
log "Validating genesis file..."
$BINARY genesis validate
if [ $? -ne 0 ]; then
    log "Error: Genesis file validation failed."
    exit 1
fi

# Get validator node ID
NODE_ID=$($BINARY tendermint show-node-id)
log "Validator Node ID: $NODE_ID"
log "Chain ID: $CHAIN_ID"
log "Home directory: $HOME_DIR"

# Start the chain
log "Starting the validator..."
log "You can now test the faucet module!"
log ""
log "Example commands:"
log "  # Fund the faucet:"
log "  $BINARY tx faucet fund-faucet 10000000stake --from $VALIDATOR_NAME --keyring-backend test --chain-id $CHAIN_ID -y"
log ""
log "  # Request from faucet:"
log "  $BINARY tx faucet request 1000000 --from $VALIDATOR_NAME --keyring-backend test --chain-id $CHAIN_ID -y"
log ""
log "  # Query faucet balance:"
log "  $BINARY query faucet balance"
log ""
log "  # Query requests by address:"
log "  $BINARY query faucet requests $($BINARY keys show $VALIDATOR_NAME -a --keyring-backend test)"
log ""

$BINARY start

