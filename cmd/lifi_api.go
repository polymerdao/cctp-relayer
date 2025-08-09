package cmd

import (
	"encoding/hex"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	cctptypes "github.com/circlefin/noble-cctp/x/cctp/types"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"

	"github.com/strangelove-ventures/noble-cctp-relayer/ethereum"
	"github.com/strangelove-ventures/noble-cctp-relayer/types"
)

// USDC contract addresses for supported chains
var usdcContracts = map[int64]string{
	1:     "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", // Ethereum
	42161: "0xaf88d065e77c8cC2239327C5EDb3A432268e5831", // Arbitrum
	10:    "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85", // Optimism
	43114: "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E", // Avalanche
}

// Chain names mapping
var chainNames = map[int64]string{
	1:     "Ethereum",
	42161: "Arbitrum One",
	10:    "Optimism",
	43114: "Avalanche",
}

// getRoutes returns available transfer routes between EVM chains
func getRoutes(c *gin.Context) {
	cfg := c.MustGet("config").(*types.Config)
	
	var routes []types.Route
	
	// Only process EVM chains (skip Noble)
	for fromName, fromChainConfig := range cfg.Chains {
		if fromName == "noble" {
			continue
		}
		
		fromEthConfig, ok := fromChainConfig.(*ethereum.ChainConfig)
		if !ok {
			continue
		}
		
		// Check enabled routes for this source domain
		destDomains, exists := cfg.EnabledRoutes[fromEthConfig.Domain]
		if !exists {
			continue
		}
		
		for _, destDomain := range destDomains {
			// Find the destination chain config
			for toName, toChainConfig := range cfg.Chains {
				if toName == "noble" {
					continue // Skip Noble
				}
				
				toEthConfig, ok := toChainConfig.(*ethereum.ChainConfig)
				if !ok || toEthConfig.Domain != destDomain {
					continue
				}
				
				// Create route
				fromTokenAddr, exists := usdcContracts[fromEthConfig.ChainID]
				if !exists {
					continue
				}
				
				toTokenAddr, exists := usdcContracts[toEthConfig.ChainID]
				if !exists {
					continue
				}
				
				route := types.Route{
					FromChainID: strconv.FormatInt(fromEthConfig.ChainID, 10),
					ToChainID:   strconv.FormatInt(toEthConfig.ChainID, 10),
					FromToken: types.TokenInfo{
						Address:  fromTokenAddr,
						Symbol:   "USDC",
						Name:     "USD Coin",
						Decimals: 6,
					},
					ToToken: types.TokenInfo{
						Address:  toTokenAddr,
						Symbol:   "USDC",
						Name:     "USD Coin",
						Decimals: 6,
					},
					MinAmount:         strconv.FormatUint(fromEthConfig.MinMintAmount, 10),
					MaxAmount:         "1000000000000", // 1M USDC
					EstimatedDuration: 900,             // 15 minutes
					Available:         true,
				}
				
				routes = append(routes, route)
			}
		}
	}
	
	c.JSON(http.StatusOK, types.RoutesResponse{Routes: routes})
}

// getQuote returns a quote for a transfer
func getQuote(c *gin.Context) {
	var req types.QuoteRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}
	
	cfg := c.MustGet("config").(*types.Config)
	registeredDomains := c.MustGet("registeredDomains").(map[types.Domain]types.Chain)
	
	// Parse chain IDs
	fromChainID, err := strconv.ParseInt(req.FromChain, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fromChain"})
		return
	}
	
	toChainID, err := strconv.ParseInt(req.ToChain, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid toChain"})
		return
	}
	
	// Validate USDC tokens
	expectedFromToken, exists := usdcContracts[fromChainID]
	if !exists || !strings.EqualFold(req.FromToken, expectedFromToken) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported fromToken"})
		return
	}
	
	expectedToToken, exists := usdcContracts[toChainID]
	if !exists || !strings.EqualFold(req.ToToken, expectedToToken) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported toToken"})
		return
	}
	
	// Parse amount
	fromAmount, ok := new(big.Int).SetString(req.FromAmount, 10)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid fromAmount"})
		return
	}
	
	// Find source chain config and domain
	var fromDomain types.Domain
	var minMintAmount uint64
	for _, chainConfig := range cfg.Chains {
		if ethConfig, ok := chainConfig.(*ethereum.ChainConfig); ok && ethConfig.ChainID == fromChainID {
			fromDomain = ethConfig.Domain
			break
		}
	}
	
	// Find destination chain config
	for _, chainConfig := range cfg.Chains {
		if ethConfig, ok := chainConfig.(*ethereum.ChainConfig); ok && ethConfig.ChainID == toChainID {
			minMintAmount = ethConfig.MinMintAmount
			break
		}
	}
	
	// Validate route exists
	destDomains, exists := cfg.EnabledRoutes[fromDomain]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Route not enabled"})
		return
	}
	
	var routeEnabled bool
	var destDomain types.Domain
	for _, dd := range destDomains {
		for _, chainConfig := range cfg.Chains {
			if ethConfig, ok := chainConfig.(*ethereum.ChainConfig); ok && ethConfig.ChainID == toChainID {
				if ethConfig.Domain == dd {
					routeEnabled = true
					destDomain = dd
					break
				}
			}
		}
		if routeEnabled {
			break
		}
	}
	
	if !routeEnabled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Route not enabled"})
		return
	}
	
	// Check minimum amount
	if fromAmount.Cmp(new(big.Int).SetUint64(minMintAmount)) < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount below minimum"})
		return
	}
	
	// Validate that source chain exists in registered domains
	if _, exists := registeredDomains[fromDomain]; !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Source chain not available"})
		return
	}
	
	// For CCTP, it's 1:1 transfer (no fees deducted from amount)
	toAmount := req.FromAmount
	toAmountMin := req.FromAmount
	
	// Estimate gas (this is simplified - in practice you'd call the chain's gas estimation)
	gasEstimate := "200000" // Typical gas for CCTP burn
	
	// Calculate gas cost (simplified - use current gas price * gas estimate)
	// This should ideally fetch current gas price from the chain
	gasPrice := int64(20000000000) // 20 gwei
	gasCostWei := gasPrice * 200000
	
	feeCosts := []types.FeeCost{
		{
			Name:         "Gas fee",
			Description:  "Transaction execution cost",
			ChainID:      req.FromChain,
			TokenAddress: "0x0000000000000000000000000000000000000000", // Native token
			Amount:       strconv.FormatInt(gasCostWei, 10),
			Included:     false,
		},
	}
	
	// Generate transaction data for CCTP burn
	// This is simplified - in practice you'd generate the actual calldata
	messageTransmitter := ""
	for _, chainConfig := range cfg.Chains {
		if ethConfig, ok := chainConfig.(*ethereum.ChainConfig); ok && ethConfig.ChainID == fromChainID {
			messageTransmitter = ethConfig.MessageTransmitter
			break
		}
	}
	
	// Generate burn transaction data (simplified)
	txData := generateBurnCalldata(req.ToAddress, fromAmount, uint32(destDomain))
	
	response := types.QuoteResponse{
		ToAmount:          toAmount,
		ToAmountMin:       toAmountMin,
		ExecutionDuration: 900, // 15 minutes
		GasEstimate:       gasEstimate,
		FeeCosts:          feeCosts,
		TransactionRequest: types.TransactionRequest{
			From:     req.ToAddress, // This would typically be set by the caller
			To:       messageTransmitter,
			ChainID:  req.FromChain,
			Data:     txData,
			Value:    "0",
			GasLimit: gasEstimate,
		},
	}
	
	// Set deadline to 10 minutes from now
	deadline := time.Now().Add(10 * time.Minute)
	response.Deadline = &deadline
	
	c.JSON(http.StatusOK, response)
}

// generateBurnCalldata creates the calldata for a CCTP burn transaction
func generateBurnCalldata(recipient string, amount *big.Int, destDomain uint32) string {
	// This is a simplified version - in practice you'd use the actual ABI encoder
	// Function selector for depositForBurn(uint256,uint32,bytes32,address)
	selector := crypto.Keccak256Hash([]byte("depositForBurn(uint256,uint32,bytes32,address)")).Bytes()[:4]
	
	// Convert recipient address to bytes32
	recipientAddr := common.HexToAddress(recipient)
	var recipientBytes32 [32]byte
	copy(recipientBytes32[12:], recipientAddr.Bytes())
	
	// This is simplified - real implementation would properly encode the ABI call
	calldata := "0x" + hex.EncodeToString(selector) + "..."
	
	return calldata
}

// getTransactionStatus returns the status of a cross-chain transfer
func getTransactionStatus(c *gin.Context) {
	txHash := c.Param("txHash")
	
	// Get transaction from existing state
	tx, ok := State.Load(txHash)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaction not found"})
		return
	}
	
	// Only handle EVM chains - filter out Noble transactions
	var relevantMsgs []*types.MessageState
	for _, msg := range tx.Msgs {
		// Skip Noble domain (4)
		if msg.SourceDomain == 4 || msg.DestDomain == 4 {
			continue
		}
		relevantMsgs = append(relevantMsgs, msg)
	}
	
	if len(relevantMsgs) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No EVM transactions found"})
		return
	}
	
	// Take the first relevant message (CCTP typically has one message per tx)
	msg := relevantMsgs[0]
	
	// Map internal status to LI.FI format
	status, substatus, substatusMessage := mapStatusToLiFi(msg.Status)
	
	response := types.TransactionStatusResponse{
		Status:           status,
		Substatus:        substatus,
		SubstatusMessage: substatusMessage,
	}
	
	// Add sending transaction info
	if msg.SourceTxHash != "" {
		fromChainID := getChainIDFromDomain(msg.SourceDomain)
		if fromChainID != "" {
			tokenAddr, _ := usdcContracts[mustParseInt64(fromChainID)]
			
			// Parse amount from message body
			amount := "0"
			if bm, err := new(cctptypes.BurnMessage).Parse(msg.MsgBody); err == nil {
				amount = bm.Amount.String()
			}
			
			response.Sending = &types.TransactionInfo{
				TxHash:       msg.SourceTxHash,
				ChainID:      fromChainID,
				TokenAddress: tokenAddr,
				Amount:       amount,
				Timestamp:    msg.Created.Unix(),
			}
		}
	}
	
	// Add receiving transaction info if completed
	if msg.Status == types.Complete && msg.DestTxHash != "" {
		toChainID := getChainIDFromDomain(msg.DestDomain)
		if toChainID != "" {
			tokenAddr, _ := usdcContracts[mustParseInt64(toChainID)]
			
			// Parse amount from message body  
			amount := "0"
			if bm, err := new(cctptypes.BurnMessage).Parse(msg.MsgBody); err == nil {
				amount = bm.Amount.String()
			}
			
			response.Receiving = &types.TransactionInfo{
				TxHash:       msg.DestTxHash,
				ChainID:      toChainID,
				TokenAddress: tokenAddr,
				Amount:       amount,
				Timestamp:    msg.Updated.Unix(),
			}
		}
	}
	
	// Add attestation info if available
	if msg.IrisLookupID != "" {
		attestationStatus := "processing"
		if msg.Status == types.Attested || msg.Status == types.Complete {
			attestationStatus = "complete"
		} else if msg.Status == types.Failed {
			attestationStatus = "failed"
		}
		
		response.Attestation = &types.AttestationInfo{
			IrisLookupID: msg.IrisLookupID,
			Status:       attestationStatus,
			RetrievedAt:  msg.Updated.Unix(),
		}
	}
	
	c.JSON(http.StatusOK, response)
}

// mapStatusToLiFi converts internal message status to LI.FI format
func mapStatusToLiFi(status string) (string, string, string) {
	switch status {
	case types.Created:
		return "PENDING", "INITIATED", "Transfer initiated"
	case types.Pending:
		return "PENDING", "PENDING_CONFIRMATIONS", "Waiting for confirmations"
	case types.Attested:
		return "PENDING", "BROADCASTED", "Broadcasting to destination"
	case types.Complete:
		return "DONE", "COMPLETED", "Transfer completed successfully"
	case types.Failed:
		return "FAILED", "FAILED", "Transfer failed"
	case types.Filtered:
		return "FAILED", "FILTERED", "Transfer filtered out"
	default:
		return "PENDING", "UNKNOWN", "Status unknown"
	}
}

// getChainIDFromDomain returns the chain ID string for a given domain
func getChainIDFromDomain(domain types.Domain) string {
	switch domain {
	case 0:
		return "1" // Ethereum
	case 1:
		return "43114" // Avalanche
	case 2:
		return "10" // Optimism
	case 3:
		return "42161" // Arbitrum
	default:
		return ""
	}
}

// mustParseInt64 is a helper to parse int64, panics on error (use carefully)
func mustParseInt64(s string) int64 {
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(err)
	}
	return val
}

// getConfig returns bridge configuration information
func getConfig(c *gin.Context) {
	cfg := c.MustGet("config").(*types.Config)
	
	var supportedChains []types.ChainInfo
	
	// Only include EVM chains
	for name, chainConfig := range cfg.Chains {
		if name == "noble" {
			continue
		}
		
		ethConfig, ok := chainConfig.(*ethereum.ChainConfig)
		if !ok {
			continue
		}
		
		chainName, exists := chainNames[ethConfig.ChainID]
		if !exists {
			chainName = name
		}
		
		chainInfo := types.ChainInfo{
			ChainID:               strconv.FormatInt(ethConfig.ChainID, 10),
			Name:                  chainName,
			Domain:                int(ethConfig.Domain),
			ConfirmationsRequired: 64, // Typical for CCTP
			BlockTime:             getBlockTime(ethConfig.ChainID),
			Contracts: map[string]string{
				"messageTransmitter": ethConfig.MessageTransmitter,
			},
		}
		
		supportedChains = append(supportedChains, chainInfo)
	}
	
	response := types.ConfigResponse{
		BridgeName: "Noble CCTP Bridge",
		Version:    "1.0.0",
		SupportedChains: supportedChains,
		Fees: types.FeeInfo{
			Type:        "gas-only",
			Description: "CCTP transfers only require gas fees - no protocol fees",
		},
		AttestationService: types.AttestationServiceInfo{
			Provider:            "Circle",
			URL:                 cfg.Circle.AttestationBaseURL,
			AvgConfirmationTime: 900, // 15 minutes typical
		},
	}
	
	c.JSON(http.StatusOK, response)
}

// getBlockTime returns typical block time in milliseconds for a chain
func getBlockTime(chainID int64) int {
	switch chainID {
	case 1:
		return 12000 // Ethereum: 12 seconds
	case 42161:
		return 260 // Arbitrum: ~0.26 seconds
	case 10:
		return 2000 // Optimism: 2 seconds
	case 43114:
		return 3000 // Avalanche: 3 seconds
	default:
		return 15000 // Default: 15 seconds
	}
}

// getHealth returns the operational status of the bridge
func getHealth(c *gin.Context) {
	registeredDomains := c.MustGet("registeredDomains").(map[types.Domain]types.Chain)
	
	// Check chain statuses
	chainStatuses := make(map[string]types.ChainStatus)
	overallStatus := "operational"
	
	for domain, chain := range registeredDomains {
		// Skip Noble (domain 4)
		if domain == 4 {
			continue
		}
		
		chainName := getChainNameFromDomain(domain)
		if chainName == "" {
			continue
		}
		
		latestBlock := chain.LatestBlock()
		lastFlushed := chain.LastFlushedBlock()
		
		// Calculate sync delay
		syncDelay := 0
		if latestBlock > lastFlushed {
			syncDelay = int(latestBlock - lastFlushed)
		}
		
		chainStatus := "operational"
		if latestBlock == 0 {
			chainStatus = "down"
			overallStatus = "degraded"
		} else if syncDelay > 100 {
			chainStatus = "degraded"
			if overallStatus == "operational" {
				overallStatus = "degraded"
			}
		}
		
		chainStatuses[chainName] = types.ChainStatus{
			Status:      chainStatus,
			LatestBlock: latestBlock,
			SyncDelay:   syncDelay,
		}
	}
	
	// Service statuses
	services := make(map[string]types.ServiceStatus)
	
	// Attestation service (simplified check)
	services["attestationService"] = types.ServiceStatus{
		Status: "operational", // In practice, you'd ping Circle's API
		AvgResponseTime: func() *int { i := 2500; return &i }(), // 2.5 seconds
	}
	
	// Relayer wallets (simplified check)
	services["relayerWallets"] = types.ServiceStatus{
		Status: "operational", // In practice, you'd check wallet balances
		LowBalanceWarning: func() *bool { b := false; return &b }(),
	}
	
	response := types.HealthResponse{
		Status:   overallStatus,
		Chains:   chainStatuses,
		Services: services,
	}
	
	c.JSON(http.StatusOK, response)
}

// getChainNameFromDomain returns the chain name for a given domain
func getChainNameFromDomain(domain types.Domain) string {
	switch domain {
	case 0:
		return "ethereum"
	case 1:
		return "avalanche"
	case 2:
		return "optimism"
	case 3:
		return "arbitrum"
	default:
		return ""
	}
}