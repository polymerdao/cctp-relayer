# LI.FI Bridge API Integration

This implementation adds LI.FI-compatible bridge APIs to the Noble CCTP relayer with minimal changes to the existing codebase.

## New API Endpoints

All endpoints run on the existing API server at `localhost:8000`:

### Required Endpoints

1. **`GET /routes`** - Route Discovery
   - Returns available EVM-to-EVM USDC transfer routes
   - Excludes Noble (Cosmos) chain routes
   - Uses existing `EnabledRoutes` configuration

2. **`GET /quote`** - Transfer Quotes
   - Provides transfer estimates and transaction data
   - Validates routes and minimum amounts
   - Returns gas estimates and fee breakdown
   - Generates transaction data for CCTP burns

3. **`GET /transaction/{txHash}`** - Status Tracking
   - Enhanced version of existing `/tx/{txHash}` endpoint
   - Maps internal message states to LI.FI format
   - Parses amounts from message bodies
   - Only returns EVM chain transactions

### Optional Endpoints

4. **`GET /config`** - Bridge Configuration
   - Exposes chain metadata and contracts
   - Shows fee structure (gas-only for CCTP)
   - Attestation service information

5. **`GET /health`** - Bridge Status  
   - Chain operational status
   - Sync delays and block heights
   - Service health indicators

## Implementation Details

### Files Added/Modified

- **`types/api.go`** - New API type definitions for LI.FI integration
- **`cmd/lifi_api.go`** - New API endpoint implementations
- **`cmd/process.go`** - Extended existing API server with new routes

### Key Features

- **EVM-Only Focus**: Filters out Noble (domain 4) transactions and routes
- **USDC Support**: Hardcoded USDC contract addresses for supported chains
- **Existing State Integration**: Leverages current `State` map for transaction tracking
- **Minimal Changes**: Extends existing API server without breaking changes
- **Gas Estimation**: Simplified gas cost calculation for CCTP burns

### Supported Chains (EVM Only)

| Chain | Chain ID | Domain | USDC Contract |
|-------|----------|--------|---------------|
| Ethereum | 1 | 0 | 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48 |
| Arbitrum | 42161 | 3 | 0xaf88d065e77c8cC2239327C5EDb3A432268e5831 |
| Optimism | 10 | 2 | 0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85 |
| Avalanche | 43114 | 1 | 0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E |

### Status Mapping

Internal CCTP states are mapped to LI.FI format:

| CCTP Status | LI.FI Status | LI.FI Substatus |
|-------------|--------------|-----------------|
| `created` | `PENDING` | `INITIATED` |
| `pending` | `PENDING` | `PENDING_CONFIRMATIONS` |
| `attested` | `PENDING` | `BROADCASTED` |
| `complete` | `DONE` | `COMPLETED` |
| `failed` | `FAILED` | `FAILED` |
| `filtered` | `FAILED` | `FILTERED` |

## Usage

Start the relayer with existing configuration:

```bash
./noble-cctp-relayer start --config ./config/sample-config.yaml
```

The LI.FI APIs will be available at:
- http://localhost:8000/routes
- http://localhost:8000/quote
- http://localhost:8000/transaction/{txHash}
- http://localhost:8000/config
- http://localhost:8000/health

## Configuration

No additional configuration required. The implementation uses:
- Existing `enabled-routes` for route discovery
- Chain configs for gas estimates and minimum amounts
- Circle attestation settings for service information

## Testing

Example API calls:

```bash
# Get available routes
curl http://localhost:8000/routes

# Get quote for 100 USDC Ethereum -> Arbitrum
curl "http://localhost:8000/quote?fromChain=1&toChain=42161&fromToken=0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48&toToken=0xaf88d065e77c8cC2239327C5EDb3A432268e5831&fromAmount=100000000&toAddress=0x..."

# Check transaction status
curl http://localhost:8000/transaction/0x...

# Get bridge config
curl http://localhost:8000/config

# Check health
curl http://localhost:8000/health
```