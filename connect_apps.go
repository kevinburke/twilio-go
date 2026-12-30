package twilio

import (
	"context"
	"net/url"
)

// ConnectApp lets a third-party application access a Twilio account.
type ConnectApp struct {
	AccountSid                string   `json:"account_sid"`
	AuthorizeRedirectURL      string   `json:"authorize_redirect_url"`
	CompanyName               string   `json:"company_name"`
	DeauthorizeCallbackMethod string   `json:"deauthorize_callback_method"`
	DeauthorizeCallbackURL    string   `json:"deauthorize_callback_url"`
	Description               string   `json:"description"`
	FriendlyName              string   `json:"friendly_name"`
	HomepageURL               string   `json:"homepage_url"`
	Permissions               []string `json:"permissions"`
	Sid                       string   `json:"sid"`
	URI                       string   `json:"uri"`
}

const connectAppPathPart = "ConnectApps"

type ConnectAppService struct {
	client *Client
}

type ConnectAppPage struct {
	Page
	ConnectApps []*ConnectApp `json:"connect_apps"`
}

// GetPage returns the first page matching the supplied filters.
func (s *ConnectAppService) GetPage(ctx context.Context, data url.Values) (*ConnectAppPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *ConnectAppService) GetPageIterator(data url.Values) *ResourcePageIterator[ConnectAppPage] {
	return &ResourcePageIterator[ConnectAppPage]{iter: NewPageIterator(s.client, data, connectAppPathPart)}
}

// Get returns the Connect app with the given SID.
func (s *ConnectAppService) Get(ctx context.Context, sid string) (*ConnectApp, error) {
	result := new(ConnectApp)
	err := s.client.GetResource(ctx, connectAppPathPart, sid, result)
	return result, err
}

// Update changes a Connect app’s settings or permissions.
func (s *ConnectAppService) Update(ctx context.Context, sid string, data url.Values) (*ConnectApp, error) {
	result := new(ConnectApp)
	err := s.client.UpdateResource(ctx, connectAppPathPart, sid, data, result)
	return result, err
}

// Delete removes a Connect app.
func (s *ConnectAppService) Delete(ctx context.Context, sid string) error {
	return s.client.DeleteResource(ctx, connectAppPathPart, sid)
}

// AuthorizedConnectApp describes an app authorized by this account.
type AuthorizedConnectApp struct {
	AccountSid             string   `json:"account_sid"`
	ConnectAppCompanyName  string   `json:"connect_app_company_name"`
	ConnectAppDescription  string   `json:"connect_app_description"`
	ConnectAppFriendlyName string   `json:"connect_app_friendly_name"`
	ConnectAppHomepageURL  string   `json:"connect_app_homepage_url"`
	ConnectAppSid          string   `json:"connect_app_sid"`
	Permissions            []string `json:"permissions"`
	URI                    string   `json:"uri"`
}

const authorizedConnectAppPathPart = "AuthorizedConnectApps"

type AuthorizedConnectAppService struct {
	client *Client
}

type AuthorizedConnectAppPage struct {
	Page
	AuthorizedConnectApps []*AuthorizedConnectApp `json:"authorized_connect_apps"`
}

// GetPage returns the first page matching the supplied filters.
func (s *AuthorizedConnectAppService) GetPage(ctx context.Context, data url.Values) (*AuthorizedConnectAppPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *AuthorizedConnectAppService) GetPageIterator(data url.Values) *ResourcePageIterator[AuthorizedConnectAppPage] {
	return &ResourcePageIterator[AuthorizedConnectAppPage]{iter: NewPageIterator(s.client, data, authorizedConnectAppPathPart)}
}

// Get returns the permissions granted to a Connect app.
func (s *AuthorizedConnectAppService) Get(ctx context.Context, connectAppSid string) (*AuthorizedConnectApp, error) {
	result := new(AuthorizedConnectApp)
	err := s.client.GetResource(ctx, authorizedConnectAppPathPart, connectAppSid, result)
	return result, err
}
