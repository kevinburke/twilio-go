package twilio

import (
	"context"
	"net/url"
)

// ShortCode is an SMS short code assigned to the account.
type ShortCode struct {
	AccountSid        string     `json:"account_sid"`
	APIVersion        string     `json:"api_version"`
	DateCreated       TwilioTime `json:"date_created"`
	DateUpdated       TwilioTime `json:"date_updated"`
	FriendlyName      string     `json:"friendly_name"`
	ShortCode         string     `json:"short_code"`
	Sid               string     `json:"sid"`
	SMSFallbackMethod string     `json:"sms_fallback_method"`
	SMSFallbackURL    string     `json:"sms_fallback_url"`
	SMSMethod         string     `json:"sms_method"`
	SMSURL            string     `json:"sms_url"`
	URI               string     `json:"uri"`
}

const shortCodePathPart = "SMS/ShortCodes"

type ShortCodeService struct {
	client *Client
}

type ShortCodePage struct {
	Page
	ShortCodes []*ShortCode `json:"short_codes"`
}

// GetPage returns the first page matching the supplied filters.
func (s *ShortCodeService) GetPage(ctx context.Context, data url.Values) (*ShortCodePage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *ShortCodeService) GetPageIterator(data url.Values) *ResourcePageIterator[ShortCodePage] {
	return &ResourcePageIterator[ShortCodePage]{iter: NewPageIterator(s.client, data, shortCodePathPart)}
}

// Get returns an SMS short code by SID.
func (s *ShortCodeService) Get(ctx context.Context, sid string) (*ShortCode, error) {
	result := new(ShortCode)
	err := s.client.GetResource(ctx, shortCodePathPart, sid, result)
	return result, err
}

// Update changes the friendly name or SMS settings for a short code.
func (s *ShortCodeService) Update(ctx context.Context, sid string, data url.Values) (*ShortCode, error) {
	result := new(ShortCode)
	err := s.client.UpdateResource(ctx, shortCodePathPart, sid, data, result)
	return result, err
}
