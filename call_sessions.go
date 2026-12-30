package twilio

import (
	"context"
	"net/url"
)

// SIPREC is a SIP recording session for a live call.
type SIPREC struct {
	Sid         string     `json:"sid"`
	AccountSid  string     `json:"account_sid"`
	CallSid     string     `json:"call_sid"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	DateUpdated TwilioTime `json:"date_updated"`
	URI         string     `json:"uri"`
}

// CreateSIPREC starts a SIP recording session.
func (s *CallService) CreateSIPREC(ctx context.Context, callSid string, data url.Values) (*SIPREC, error) {
	result := new(SIPREC)
	err := s.client.CreateResource(ctx, callsPathPart+"/"+callSid+"/Siprec", data, result)
	return result, err
}

// UpdateSIPREC stops the session when Status is set to "stopped".
func (s *CallService) UpdateSIPREC(ctx context.Context, callSid, sid string, data url.Values) (*SIPREC, error) {
	result := new(SIPREC)
	err := s.client.UpdateResource(ctx, callsPathPart+"/"+callSid+"/Siprec", sid, data, result)
	return result, err
}

// Stream is a live media stream for a call.
type Stream struct {
	Sid         string     `json:"sid"`
	AccountSid  string     `json:"account_sid"`
	CallSid     string     `json:"call_sid"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	DateUpdated TwilioTime `json:"date_updated"`
	URI         string     `json:"uri"`
}

// CreateStream starts streaming audio to the supplied WebSocket Url.
func (s *CallService) CreateStream(ctx context.Context, callSid string, data url.Values) (*Stream, error) {
	result := new(Stream)
	err := s.client.CreateResource(ctx, callsPathPart+"/"+callSid+"/Streams", data, result)
	return result, err
}

// UpdateStream stops the session when Status is set to "stopped".
func (s *CallService) UpdateStream(ctx context.Context, callSid, sid string, data url.Values) (*Stream, error) {
	result := new(Stream)
	err := s.client.UpdateResource(ctx, callsPathPart+"/"+callSid+"/Streams", sid, data, result)
	return result, err
}

// RealtimeTranscription is a live transcription session for a call.
type RealtimeTranscription struct {
	Sid         string     `json:"sid"`
	AccountSid  string     `json:"account_sid"`
	CallSid     string     `json:"call_sid"`
	Name        string     `json:"name"`
	Status      string     `json:"status"`
	DateUpdated TwilioTime `json:"date_updated"`
	URI         string     `json:"uri"`
}

// CreateRealtimeTranscription starts transcribing a live call.
func (s *CallService) CreateRealtimeTranscription(ctx context.Context, callSid string, data url.Values) (*RealtimeTranscription, error) {
	result := new(RealtimeTranscription)
	err := s.client.CreateResource(ctx, callsPathPart+"/"+callSid+"/Transcriptions", data, result)
	return result, err
}

// UpdateRealtimeTranscription stops the session when Status is set to "stopped".
func (s *CallService) UpdateRealtimeTranscription(ctx context.Context, callSid, sid string, data url.Values) (*RealtimeTranscription, error) {
	result := new(RealtimeTranscription)
	err := s.client.UpdateResource(ctx, callsPathPart+"/"+callSid+"/Transcriptions", sid, data, result)
	return result, err
}

// UserDefinedMessage is a message sent to a call.
type UserDefinedMessage struct {
	AccountSid  string     `json:"account_sid"`
	CallSid     string     `json:"call_sid"`
	Sid         string     `json:"sid"`
	DateCreated TwilioTime `json:"date_created"`
}

// CreateUserDefinedMessage sends a message to the call.
func (s *CallService) CreateUserDefinedMessage(ctx context.Context, callSid string, data url.Values) (*UserDefinedMessage, error) {
	result := new(UserDefinedMessage)
	err := s.client.CreateResource(ctx, callsPathPart+"/"+callSid+"/UserDefinedMessages", data, result)
	return result, err
}

// UserDefinedMessageSubscription associates a callback with a call.
type UserDefinedMessageSubscription struct {
	AccountSid  string     `json:"account_sid"`
	CallSid     string     `json:"call_sid"`
	Sid         string     `json:"sid"`
	DateCreated TwilioTime `json:"date_created"`
	URI         string     `json:"uri"`
}

// CreateUserDefinedMessageSubscription subscribes a callback to messages from the call.
func (s *CallService) CreateUserDefinedMessageSubscription(ctx context.Context, callSid string, data url.Values) (*UserDefinedMessageSubscription, error) {
	result := new(UserDefinedMessageSubscription)
	err := s.client.CreateResource(ctx, callsPathPart+"/"+callSid+"/UserDefinedMessageSubscriptions", data, result)
	return result, err
}

// DeleteUserDefinedMessageSubscription removes a callback subscription from the call.
func (s *CallService) DeleteUserDefinedMessageSubscription(ctx context.Context, callSid, sid string) error {
	return s.client.DeleteResource(ctx, callsPathPart+"/"+callSid+"/UserDefinedMessageSubscriptions", sid)
}
