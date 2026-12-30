package twilio

import (
	"context"
	"encoding/json"
	"net/url"
)

// AssignedAddOns returns the add-ons assigned to an incoming phone number.
func (s *IncomingNumberService) AssignedAddOns(numberSid string) *AssignedAddOnService {
	return &AssignedAddOnService{client: s.client, pathPart: numbersPathPart + "/" + numberSid + "/AssignedAddOns"}
}

// AssignedAddOn describes an add-on assigned to an incoming phone number.
type AssignedAddOn struct {
	Sid             string            `json:"sid"`
	AccountSid      string            `json:"account_sid"`
	ResourceSid     string            `json:"resource_sid"`
	FriendlyName    string            `json:"friendly_name"`
	Description     string            `json:"description"`
	Configuration   json.RawMessage   `json:"configuration"`
	UniqueName      string            `json:"unique_name"`
	DateCreated     TwilioTime        `json:"date_created"`
	DateUpdated     TwilioTime        `json:"date_updated"`
	URI             string            `json:"uri"`
	SubresourceURIs map[string]string `json:"subresource_uris"`
}

type AssignedAddOnService struct {
	client   *Client
	pathPart string
}

type AssignedAddOnPage struct {
	Page
	AssignedAddOns []*AssignedAddOn `json:"assigned_add_ons"`
}

// GetPage returns the first page matching the supplied filters.
func (s *AssignedAddOnService) GetPage(ctx context.Context, data url.Values) (*AssignedAddOnPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *AssignedAddOnService) GetPageIterator(data url.Values) *ResourcePageIterator[AssignedAddOnPage] {
	return &ResourcePageIterator[AssignedAddOnPage]{iter: NewPageIterator(s.client, data, s.pathPart)}
}

// Get returns the configuration of an assigned add-on.
func (s *AssignedAddOnService) Get(ctx context.Context, sid string) (*AssignedAddOn, error) {
	result := new(AssignedAddOn)
	err := s.client.GetResource(ctx, s.pathPart, sid, result)
	return result, err
}

// Create assigns the given InstalledAddOnSid to this phone number.
func (s *AssignedAddOnService) Create(ctx context.Context, data url.Values) (*AssignedAddOn, error) {
	result := new(AssignedAddOn)
	err := s.client.CreateResource(ctx, s.pathPart, data, result)
	return result, err
}

// Delete removes the assignment from this phone number.
func (s *AssignedAddOnService) Delete(ctx context.Context, sid string) error {
	return s.client.DeleteResource(ctx, s.pathPart, sid)
}

// Extensions returns the extensions for the specified add-on assignment.
func (s *AssignedAddOnService) Extensions(assignedAddOnSid string) *AssignedAddOnExtensionService {
	return &AssignedAddOnExtensionService{client: s.client, pathPart: s.pathPart + "/" + assignedAddOnSid + "/Extensions"}
}

// AssignedAddOnExtension reports whether an add-on is enabled for a product.
type AssignedAddOnExtension struct {
	Sid              string `json:"sid"`
	AccountSid       string `json:"account_sid"`
	ResourceSid      string `json:"resource_sid"`
	AssignedAddOnSid string `json:"assigned_add_on_sid"`
	FriendlyName     string `json:"friendly_name"`
	ProductName      string `json:"product_name"`
	UniqueName       string `json:"unique_name"`
	URI              string `json:"uri"`
	Enabled          bool   `json:"enabled"`
}

type AssignedAddOnExtensionService struct {
	client   *Client
	pathPart string
}

type AssignedAddOnExtensionPage struct {
	Page
	Extensions []*AssignedAddOnExtension `json:"extensions"`
}

// GetPage returns the first page matching the supplied filters.
func (s *AssignedAddOnExtensionService) GetPage(ctx context.Context, data url.Values) (*AssignedAddOnExtensionPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *AssignedAddOnExtensionService) GetPageIterator(data url.Values) *ResourcePageIterator[AssignedAddOnExtensionPage] {
	return &ResourcePageIterator[AssignedAddOnExtensionPage]{iter: NewPageIterator(s.client, data, s.pathPart)}
}

// Get returns an extension of the assigned add-on.
func (s *AssignedAddOnExtensionService) Get(ctx context.Context, sid string) (*AssignedAddOnExtension, error) {
	result := new(AssignedAddOnExtension)
	err := s.client.GetResource(ctx, s.pathPart, sid, result)
	return result, err
}
