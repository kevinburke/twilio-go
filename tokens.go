package twilio

import (
	"context"
	"net/url"
)

// ICEServer contains connection information for a STUN or TURN server.
type ICEServer struct {
	URLs       string `json:"urls"`
	Username   string `json:"username"`
	Credential string `json:"credential"`
}

// Token contains temporary credentials for the Network Traversal Service.
type Token struct {
	AccountSid  string      `json:"account_sid"`
	DateCreated TwilioTime  `json:"date_created"`
	DateUpdated TwilioTime  `json:"date_updated"`
	ICEServers  []ICEServer `json:"ice_servers"`
	Password    string      `json:"password"`
	TTL         string      `json:"ttl"`
	Username    string      `json:"username"`
}

type TokenService struct {
	client *Client
}

// Create requests ICE server credentials. Set Ttl in seconds to specify their lifetime.
func (s *TokenService) Create(ctx context.Context, data url.Values) (*Token, error) {
	token := new(Token)
	err := s.client.CreateResource(ctx, "Tokens", data, token)
	return token, err
}
