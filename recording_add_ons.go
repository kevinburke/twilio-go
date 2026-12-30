package twilio

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
)

// AddOnResults returns the add-on results for the given recording.
func (s *RecordingService) AddOnResults(recordingSid string) *RecordingAddOnResultService {
	return &RecordingAddOnResultService{client: s.client, pathPart: recordingsPathPart + "/" + recordingSid + "/AddOnResults"}
}

// RecordingAddOnResult describes the processing of a recording by an add-on.
type RecordingAddOnResult struct {
	Sid                   string            `json:"sid"`
	AccountSid            string            `json:"account_sid"`
	Status                string            `json:"status"`
	AddOnSid              string            `json:"add_on_sid"`
	AddOnConfigurationSid string            `json:"add_on_configuration_sid"`
	DateCreated           TwilioTime        `json:"date_created"`
	DateUpdated           TwilioTime        `json:"date_updated"`
	DateCompleted         TwilioTime        `json:"date_completed"`
	ReferenceSid          string            `json:"reference_sid"`
	SubresourceURIs       map[string]string `json:"subresource_uris"`
}

type RecordingAddOnResultService struct {
	client   *Client
	pathPart string
}

type RecordingAddOnResultPage struct {
	Page
	AddOnResults []*RecordingAddOnResult `json:"add_on_results"`
}

// GetPage returns the first page matching the supplied filters.
func (s *RecordingAddOnResultService) GetPage(ctx context.Context, data url.Values) (*RecordingAddOnResultPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *RecordingAddOnResultService) GetPageIterator(data url.Values) *ResourcePageIterator[RecordingAddOnResultPage] {
	return &ResourcePageIterator[RecordingAddOnResultPage]{iter: NewPageIterator(s.client, data, s.pathPart)}
}

// Get returns the processing status and metadata for an add-on result.
func (s *RecordingAddOnResultService) Get(ctx context.Context, sid string) (*RecordingAddOnResult, error) {
	result := new(RecordingAddOnResult)
	err := s.client.GetResource(ctx, s.pathPart, sid, result)
	return result, err
}

// Delete removes an add-on result from this recording.
func (s *RecordingAddOnResultService) Delete(ctx context.Context, sid string) error {
	return s.client.DeleteResource(ctx, s.pathPart, sid)
}

// Payloads returns the payloads produced by the specified add-on result.
func (s *RecordingAddOnResultService) Payloads(addOnResultSid string) *RecordingAddOnResultPayloadService {
	return &RecordingAddOnResultPayloadService{client: s.client, pathPart: s.pathPart + "/" + addOnResultSid + "/Payloads"}
}

// RecordingAddOnResultPayload describes one output of a recording add-on.
type RecordingAddOnResultPayload struct {
	Sid                   string            `json:"sid"`
	AddOnResultSid        string            `json:"add_on_result_sid"`
	AccountSid            string            `json:"account_sid"`
	Label                 string            `json:"label"`
	AddOnSid              string            `json:"add_on_sid"`
	AddOnConfigurationSid string            `json:"add_on_configuration_sid"`
	ContentType           string            `json:"content_type"`
	DateCreated           TwilioTime        `json:"date_created"`
	DateUpdated           TwilioTime        `json:"date_updated"`
	ReferenceSid          string            `json:"reference_sid"`
	SubresourceURIs       map[string]string `json:"subresource_uris"`
}

type RecordingAddOnResultPayloadService struct {
	client   *Client
	pathPart string
}

type RecordingAddOnResultPayloadPage struct {
	Page
	Payloads []*RecordingAddOnResultPayload `json:"payloads"`
}

// GetPage returns the first page matching the supplied filters.
func (s *RecordingAddOnResultPayloadService) GetPage(ctx context.Context, data url.Values) (*RecordingAddOnResultPayloadPage, error) {
	return s.GetPageIterator(data).Next(ctx)
}

// GetPageIterator retrieves successive pages matching the supplied filters.
func (s *RecordingAddOnResultPayloadService) GetPageIterator(data url.Values) *ResourcePageIterator[RecordingAddOnResultPayloadPage] {
	return &ResourcePageIterator[RecordingAddOnResultPayloadPage]{iter: NewPageIterator(s.client, data, s.pathPart)}
}

// Get returns metadata for an output. Use GetData to locate the payload.
func (s *RecordingAddOnResultPayloadService) Get(ctx context.Context, sid string) (*RecordingAddOnResultPayload, error) {
	result := new(RecordingAddOnResultPayload)
	err := s.client.GetResource(ctx, s.pathPart, sid, result)
	return result, err
}

// Delete removes one output from this result.
func (s *RecordingAddOnResultPayloadService) Delete(ctx context.Context, sid string) error {
	return s.client.DeleteResource(ctx, s.pathPart, sid)
}

// RecordingAddOnResultPayloadData contains the URL of an add-on payload.
type RecordingAddOnResultPayloadData struct {
	RedirectTo string `json:"redirect_to"`
}

// GetData returns the redirect to the payload without downloading it. Twilio
// can supply the destination in the Location header or the JSON response.
func (s *RecordingAddOnResultPayloadService) GetData(ctx context.Context, payloadSid string) (*RecordingAddOnResultPayloadData, error) {
	path := s.client.FullPath(s.pathPart + "/" + payloadSid + "/Data")
	req, err := s.client.apiRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	// Keep the caller's transport, timeout and cookie jar. Only this request
	// should stop at the redirect.
	client := *s.client.Client.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		if parse := s.client.ErrorParser; parse != nil {
			return nil, parse(resp)
		}
		return nil, parseTwilioError(resp)
	}
	if resp.StatusCode == http.StatusTemporaryRedirect && resp.Header.Get("Location") != "" {
		location, err := resp.Location()
		if err != nil {
			return nil, err
		}
		return &RecordingAddOnResultPayloadData{RedirectTo: location.String()}, nil
	}
	var data RecordingAddOnResultPayloadData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if data.RedirectTo == "" {
		return nil, errors.New("twilio: missing redirect URL for recording add-on payload")
	}
	return &data, nil
}
