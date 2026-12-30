package twilio

import (
	"context"
	"net/url"
)

type UsageService struct {
	Records  *UsageRecordService
	Triggers *UsageTriggerService
}

// UsageRecordService lists total usage or usage for a specific time period.
type UsageRecordService struct {
	*UsageRecordList
	AllTime   *UsageRecordList
	Daily     *UsageRecordList
	LastMonth *UsageRecordList
	Monthly   *UsageRecordList
	ThisMonth *UsageRecordList
	Today     *UsageRecordList
	Yearly    *UsageRecordList
	Yesterday *UsageRecordList
}

func newUsageService(client *Client) *UsageService {
	list := func(suffix string) *UsageRecordList {
		return &UsageRecordList{client: client, pathPart: "Usage/Records" + suffix}
	}
	return &UsageService{
		Records: &UsageRecordService{
			UsageRecordList: list(""),
			AllTime:         list("/AllTime"),
			Daily:           list("/Daily"),
			LastMonth:       list("/LastMonth"),
			Monthly:         list("/Monthly"),
			ThisMonth:       list("/ThisMonth"),
			Today:           list("/Today"),
			Yearly:          list("/Yearly"),
			Yesterday:       list("/Yesterday"),
		},
		Triggers: &UsageTriggerService{client: client},
	}
}

// UsageRecord summarizes consumption and charges for one category.
type UsageRecord struct {
	AccountSid      string            `json:"account_sid"`
	APIVersion      string            `json:"api_version"`
	AsOf            string            `json:"as_of"`
	Category        string            `json:"category"`
	Count           string            `json:"count"`
	CountUnit       string            `json:"count_unit"`
	Description     string            `json:"description"`
	EndDate         string            `json:"end_date"`
	Price           string            `json:"price"`
	PriceUnit       string            `json:"price_unit"`
	StartDate       string            `json:"start_date"`
	SubresourceURIs map[string]string `json:"subresource_uris"`
	URI             string            `json:"uri"`
	Usage           string            `json:"usage"`
	UsageUnit       string            `json:"usage_unit"`
}

type UsageRecordList struct {
	client   *Client
	pathPart string
}

type UsageRecordPage struct {
	Page
	UsageRecords []*UsageRecord `json:"usage_records"`
}

// GetPage returns the first page matching the supplied filters.
func (s *UsageRecordList) GetPage(ctx context.Context, data url.Values) (*UsageRecordPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *UsageRecordList) GetPageIterator(data url.Values) *ResourcePageIterator[UsageRecordPage] {
	return &ResourcePageIterator[UsageRecordPage]{iter: NewPageIterator(s.client, data, s.pathPart)}
}

// UsageTrigger specifies a threshold for an account usage category.
type UsageTrigger struct {
	AccountSid     string     `json:"account_sid"`
	APIVersion     string     `json:"api_version"`
	CallbackMethod string     `json:"callback_method"`
	CallbackURL    string     `json:"callback_url"`
	CurrentValue   string     `json:"current_value"`
	DateCreated    TwilioTime `json:"date_created"`
	DateFired      TwilioTime `json:"date_fired"`
	DateUpdated    TwilioTime `json:"date_updated"`
	FriendlyName   string     `json:"friendly_name"`
	Recurring      string     `json:"recurring"`
	Sid            string     `json:"sid"`
	TriggerBy      string     `json:"trigger_by"`
	TriggerValue   string     `json:"trigger_value"`
	URI            string     `json:"uri"`
	UsageCategory  string     `json:"usage_category"`
	UsageRecordURI string     `json:"usage_record_uri"`
}

const usageTriggerPathPart = "Usage/Triggers"

type UsageTriggerService struct {
	client *Client
}

type UsageTriggerPage struct {
	Page
	UsageTriggers []*UsageTrigger `json:"usage_triggers"`
}

// GetPage returns the first page matching the supplied filters.
func (s *UsageTriggerService) GetPage(ctx context.Context, data url.Values) (*UsageTriggerPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *UsageTriggerService) GetPageIterator(data url.Values) *ResourcePageIterator[UsageTriggerPage] {
	return &ResourcePageIterator[UsageTriggerPage]{iter: NewPageIterator(s.client, data, usageTriggerPathPart)}
}

// Get returns the usage trigger with the given SID.
func (s *UsageTriggerService) Get(ctx context.Context, sid string) (*UsageTrigger, error) {
	result := new(UsageTrigger)
	err := s.client.GetResource(ctx, usageTriggerPathPart, sid, result)
	return result, err
}

// Create configures a callback for the supplied usage threshold.
func (s *UsageTriggerService) Create(ctx context.Context, data url.Values) (*UsageTrigger, error) {
	result := new(UsageTrigger)
	err := s.client.CreateResource(ctx, usageTriggerPathPart, data, result)
	return result, err
}

// Update changes a trigger’s callback settings or friendly name.
func (s *UsageTriggerService) Update(ctx context.Context, sid string, data url.Values) (*UsageTrigger, error) {
	result := new(UsageTrigger)
	err := s.client.UpdateResource(ctx, usageTriggerPathPart, sid, data, result)
	return result, err
}

// Delete removes the usage trigger.
func (s *UsageTriggerService) Delete(ctx context.Context, sid string) error {
	return s.client.DeleteResource(ctx, usageTriggerPathPart, sid)
}
