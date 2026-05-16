package binance

import (
	"context"

	"github.com/mixpay/connector-sdk-go/connector"
)

// Service implements connector.ExchangeConnector using Binance SAPI upstream.
type Service struct {
	Upstream connector.UpstreamClient
}

func (s *Service) Provider() string { return "binance" }

func (s *Service) SubmitWithdraw(ctx context.Context, req connector.WithdrawRequest) (*connector.WithdrawResult, error) {
	return s.Upstream.Withdraw(ctx, req)
}

func (s *Service) GetQuote(ctx context.Context, req connector.ConvertRequest) (*connector.ConvertQuote, error) {
	return s.Upstream.ConvertQuote(ctx, req)
}

func (s *Service) ValidateCredentials(ctx context.Context, clientID string) error {
	return nil
}
