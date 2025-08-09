package types

import "time"

// LI.FI Bridge API Types

// Route represents a supported transfer route
type Route struct {
	FromChainID   string      `json:"fromChainId"`
	ToChainID     string      `json:"toChainId"`
	FromToken     TokenInfo   `json:"fromToken"`
	ToToken       TokenInfo   `json:"toToken"`
	MinAmount     string      `json:"minAmount"`
	MaxAmount     string      `json:"maxAmount"`
	EstimatedDuration int     `json:"estimatedDuration"` // seconds
	Available     bool        `json:"available"`
}

// TokenInfo represents token metadata
type TokenInfo struct {
	Address  string `json:"address"`
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Decimals int    `json:"decimals"`
}

// RoutesResponse is the response for /routes endpoint
type RoutesResponse struct {
	Routes []Route `json:"routes"`
}

// QuoteRequest represents the quote request parameters
type QuoteRequest struct {
	FromChain  string `json:"fromChain" form:"fromChain" binding:"required"`
	ToChain    string `json:"toChain" form:"toChain" binding:"required"`
	FromToken  string `json:"fromToken" form:"fromToken" binding:"required"`
	ToToken    string `json:"toToken" form:"toToken" binding:"required"`
	FromAmount string `json:"fromAmount" form:"fromAmount" binding:"required"`
	ToAddress  string `json:"toAddress" form:"toAddress" binding:"required"`
	Slippage   string `json:"slippage" form:"slippage"`
}

// FeeCost represents a fee in the quote
type FeeCost struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ChainID      string `json:"chainId"`
	TokenAddress string `json:"tokenAddress"`
	Amount       string `json:"amount"`
	Included     bool   `json:"included"`
}

// TransactionRequest represents the transaction to be executed
type TransactionRequest struct {
	From     string `json:"from"`
	To       string `json:"to"`
	ChainID  string `json:"chainId"`
	Data     string `json:"data"`
	Value    string `json:"value"`
	GasLimit string `json:"gasLimit"`
}

// QuoteResponse is the response for /quote endpoint
type QuoteResponse struct {
	ToAmount           string             `json:"toAmount"`
	ToAmountMin        string             `json:"toAmountMin"`
	ExecutionDuration  int                `json:"executionDuration"`
	GasEstimate        string             `json:"gasEstimate"`
	FeeCosts          []FeeCost          `json:"feeCosts"`
	TransactionRequest TransactionRequest `json:"transactionRequest"`
	Deadline          *time.Time         `json:"deadline,omitempty"`
}

// TransactionInfo represents transaction details
type TransactionInfo struct {
	TxHash       string `json:"txHash"`
	ChainID      string `json:"chainId"`
	TokenAddress string `json:"tokenAddress"`
	Amount       string `json:"amount"`
	Timestamp    int64  `json:"timestamp"`
}

// AttestationInfo represents attestation status
type AttestationInfo struct {
	IrisLookupID string `json:"irisLookupId"`
	Status       string `json:"status"`
	RetrievedAt  int64  `json:"retrievedAt"`
}

// TransactionStatusResponse is the response for /transaction/{txHash} endpoint
type TransactionStatusResponse struct {
	Status           string           `json:"status"`
	Substatus        string           `json:"substatus"`
	SubstatusMessage string           `json:"substatusMessage"`
	Sending          *TransactionInfo `json:"sending,omitempty"`
	Receiving        *TransactionInfo `json:"receiving,omitempty"`
	Attestation      *AttestationInfo `json:"attestation,omitempty"`
}

// ChainInfo represents chain configuration
type ChainInfo struct {
	ChainID              string            `json:"chainId"`
	Name                 string            `json:"name"`
	Domain               int               `json:"domain"`
	ConfirmationsRequired int              `json:"confirmationsRequired"`
	BlockTime            int               `json:"blockTime"` // milliseconds
	Contracts            map[string]string `json:"contracts"`
}

// ConfigResponse is the response for /config endpoint
type ConfigResponse struct {
	BridgeName        string      `json:"bridgeName"`
	Version           string      `json:"version"`
	SupportedChains   []ChainInfo `json:"supportedChains"`
	Fees              FeeInfo     `json:"fees"`
	AttestationService AttestationServiceInfo `json:"attestationService"`
}

// FeeInfo represents fee structure information
type FeeInfo struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// AttestationServiceInfo represents Circle's attestation service
type AttestationServiceInfo struct {
	Provider               string `json:"provider"`
	URL                    string `json:"url"`
	AvgConfirmationTime    int    `json:"avgConfirmationTime"` // seconds
}

// ChainStatus represents the status of a chain
type ChainStatus struct {
	Status      string `json:"status"`
	LatestBlock uint64 `json:"latestBlock"`
	SyncDelay   int    `json:"syncDelay"` // blocks behind
}

// ServiceStatus represents the status of a service
type ServiceStatus struct {
	Status            string `json:"status"`
	AvgResponseTime   *int   `json:"avgResponseTime,omitempty"`   // milliseconds
	LowBalanceWarning *bool  `json:"lowBalanceWarning,omitempty"`
}

// HealthResponse is the response for /health endpoint
type HealthResponse struct {
	Status   string                    `json:"status"`
	Chains   map[string]ChainStatus    `json:"chains"`
	Services map[string]ServiceStatus  `json:"services"`
}