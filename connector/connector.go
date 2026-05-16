package connector

import "context"

// ExchangeConnector is the abstraction implemented by each mixpay-exchange-* repo.
// Business logic in payments-api talks to HTTP /v1/transfers — connectors implement upstream APIs.
type ExchangeConnector interface {
	Provider() string
	SubmitWithdraw(ctx context.Context, req WithdrawRequest) (*WithdrawResult, error)
	GetQuote(ctx context.Context, req ConvertRequest) (*ConvertQuote, error)
	ValidateCredentials(ctx context.Context, clientID string) error
}

type WithdrawRequest struct {
	TransferID         string
	ClientID           string
	DestinationAddress string
	Amount             string
	Asset              string
	Network            string
}

type WithdrawResult struct {
	Status      string
	ExternalRef string
	Provider    string
}

type ConvertRequest struct {
	ClientID  string
	FromAsset string
	ToAsset   string
	Amount    string
}

type ConvertQuote struct {
	QuoteID string
	Rate    string
	TTLSeconds int
}

// UpstreamClient is implemented per vendor (binance, coinbase) in each exchange repo.
type UpstreamClient interface {
	Withdraw(ctx context.Context, req WithdrawRequest) (*WithdrawResult, error)
	ConvertQuote(ctx context.Context, req ConvertRequest) (*ConvertQuote, error)
}
