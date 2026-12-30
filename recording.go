package twilio

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
)

type RecordingService struct {
	client *Client
}

const recordingsPathPart = "Recordings"

type Recording struct {
	Sid               string            `json:"sid"`
	Duration          TwilioDuration    `json:"duration"`
	CallSid           string            `json:"call_sid"`
	ConferenceSid     string            `json:"conference_sid"`
	Status            Status            `json:"status"`
	Source            string            `json:"source"`
	Price             string            `json:"price"`
	PriceUnit         string            `json:"price_unit"`
	StartTime         TwilioTime        `json:"start_time"`
	DateCreated       TwilioTime        `json:"date_created"`
	AccountSid        string            `json:"account_sid"`
	APIVersion        string            `json:"api_version"`
	Channels          uint              `json:"channels"`
	DateUpdated       TwilioTime        `json:"date_updated"`
	ErrorCode         int               `json:"error_code"`
	MediaURL          string            `json:"media_url"`
	EncryptionDetails json.RawMessage   `json:"encryption_details"`
	SubresourceURIs   map[string]string `json:"subresource_uris"`
	URI               string            `json:"uri"`
}

// URL returns the URL that can be used to play this recording, based on the
// extension. No error is returned if you provide an invalid extension. As of
// October 2016, the valid values are ".wav" and ".mp3".
func (r *Recording) URL(extension string) string {
	if !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}
	return strings.Join([]string{BaseURL, r.APIVersion, "Accounts", r.AccountSid, recordingsPathPart, r.Sid + extension}, "/")
}

// FriendlyPrice flips the sign of the Price (which is usually reported from
// the API as a negative number) and adds an appropriate currency symbol in
// front of it. For example, a PriceUnit of "USD" and a Price of "-1.25" is
// reported as "$1.25".
func (r *Recording) FriendlyPrice() string {
	if r == nil {
		return ""
	}
	return price(r.PriceUnit, r.Price)
}

type RecordingPage struct {
	Page
	Recordings []*Recording
}

func (r *RecordingService) Get(ctx context.Context, sid string) (*Recording, error) {
	recording := new(Recording)
	err := r.client.GetResource(ctx, recordingsPathPart, sid, recording)
	return recording, err
}

// Delete the Recording with the given sid. If the Recording has already been
// deleted, or does not exist, Delete returns nil. If another error or a
// timeout occurs, the error is returned.
func (r *RecordingService) Delete(ctx context.Context, sid string) error {
	return r.client.DeleteResource(ctx, recordingsPathPart, sid)
}

func (r *RecordingService) GetPage(ctx context.Context, data url.Values) (*RecordingPage, error) {
	iter := r.GetPageIterator(data)
	return iter.Next(ctx)
}

func (r *RecordingService) GetTranscriptions(ctx context.Context, recordingSid string, data url.Values) (*TranscriptionPage, error) {
	if data == nil {
		data = url.Values{}
	}
	tp := new(TranscriptionPage)
	err := r.client.ListResource(ctx, recordingsPathPart+"/"+recordingSid+"/Transcriptions", data, tp)
	return tp, err
}

type RecordingPageIterator struct {
	p *PageIterator
}

// GetPageIterator returns an iterator which can be used to retrieve pages.
func (r *RecordingService) GetPageIterator(data url.Values) *RecordingPageIterator {
	iter := NewPageIterator(r.client, data, recordingsPathPart)
	return &RecordingPageIterator{
		p: iter,
	}
}

// Next returns the next page of resources. If there are no more resources,
// NoMoreResults is returned.
func (r *RecordingPageIterator) Next(ctx context.Context) (*RecordingPage, error) {
	rp := new(RecordingPage)
	err := r.p.Next(ctx, rp)
	if err != nil {
		return nil, err
	}
	r.p.SetNextPageURI(rp.NextPageURI)
	return rp, nil
}

// GetTranscription returns a transcription belonging to this recording.
func (r *RecordingService) GetTranscription(ctx context.Context, recordingSid, sid string) (*Transcription, error) {
	transcription := new(Transcription)
	err := r.client.GetResource(ctx, recordingsPathPart+"/"+recordingSid+"/Transcriptions", sid, transcription)
	return transcription, err
}

// DeleteTranscription removes a transcription from this recording.
func (r *RecordingService) DeleteTranscription(ctx context.Context, recordingSid, sid string) error {
	return r.client.DeleteResource(ctx, recordingsPathPart+"/"+recordingSid+"/Transcriptions", sid)
}
