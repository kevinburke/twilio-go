package twilio

import "context"

// Balance is the current account balance in the indicated currency.
type Balance struct {
	AccountSid string `json:"account_sid"`
	Balance    string `json:"balance"`
	Currency   string `json:"currency"`
}

type BalanceService struct {
	client *Client
}

// Get returns the account balance.
func (s *BalanceService) Get(ctx context.Context) (*Balance, error) {
	balance := new(Balance)
	err := s.client.ListResource(ctx, "Balance", nil, balance)
	return balance, err
}
