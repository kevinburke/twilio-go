package twilio

import (
	"context"
	"net/url"
)

// coreOperations connects each OpenAPI operationId to a public client method.
// Use the literal parameter names for IDs so the transport can verify their
// order against the path template, even on deeply nested resources.
func coreOperations(ctx context.Context, c *Client) map[string]oaiCall {
	participants := c.Conferences.Participants("ConferenceSid")
	assignments := c.IncomingNumbers.AssignedAddOns("ResourceSid")
	extensions := assignments.Extensions("AssignedAddOnSid")
	members := c.Queues.Members("QueueSid")
	results := c.Recordings.AddOnResults("ReferenceSid")
	payloads := results.Payloads("AddOnResultSid")
	domains := c.SIP.Domains
	credentialMappings := domains.CredentialListMappings("DomainSid")
	ipMappings := domains.IPAccessControlListMappings("DomainSid")
	callCredentials := domains.AuthCallsCredentialListMappings("DomainSid")
	callIPs := domains.AuthCallsIPAccessControlListMappings("DomainSid")
	registrations := domains.AuthRegistrationsCredentialListMappings("DomainSid")
	credentials := c.SIP.CredentialLists.Credentials("CredentialListSid")
	ips := c.SIP.IPAccessControlLists.IPAddresses("IpAccessControlListSid")

	return map[string]oaiCall{
		"CreateAccount": func(data url.Values) (any, error) { return c.Accounts.Create(ctx, data) },
		"FetchAccount":  func(url.Values) (any, error) { return c.Accounts.Get(ctx, "Sid") },
		"ListAccount":   func(data url.Values) (any, error) { return c.Accounts.GetPage(ctx, data) },
		"UpdateAccount": func(data url.Values) (any, error) { return c.Accounts.Update(ctx, "Sid", data) },

		"CreateAddress": func(data url.Values) (any, error) { return c.Addresses.Create(ctx, data) },
		"DeleteAddress": func(url.Values) (any, error) { return nil, c.Addresses.Delete(ctx, "Sid") },
		"FetchAddress":  func(url.Values) (any, error) { return c.Addresses.Get(ctx, "Sid") },
		"ListDependentPhoneNumber": func(data url.Values) (any, error) {
			return c.Addresses.GetDependentPhoneNumbers(ctx, "AddressSid", data)
		},
		"ListAddress":   func(data url.Values) (any, error) { return c.Addresses.GetPage(ctx, data) },
		"UpdateAddress": func(data url.Values) (any, error) { return c.Addresses.Update(ctx, "Sid", data) },

		"CreateApplication": func(data url.Values) (any, error) { return c.Applications.Create(ctx, data) },
		"DeleteApplication": func(url.Values) (any, error) { return nil, c.Applications.Delete(ctx, "Sid") },
		"FetchApplication":  func(url.Values) (any, error) { return c.Applications.Get(ctx, "Sid") },
		"ListApplication":   func(data url.Values) (any, error) { return c.Applications.GetPage(ctx, data) },
		"UpdateApplication": func(data url.Values) (any, error) { return c.Applications.Update(ctx, "Sid", data) },

		"FetchAuthorizedConnectApp": func(url.Values) (any, error) { return c.AuthorizedConnectApps.Get(ctx, "ConnectAppSid") },
		"ListAuthorizedConnectApp":  func(data url.Values) (any, error) { return c.AuthorizedConnectApps.GetPage(ctx, data) },

		"ListAvailablePhoneNumberLocal": func(data url.Values) (any, error) { return c.AvailableNumbers.Local.GetPage(ctx, "CountryCode", data) },
		"ListAvailablePhoneNumberMachineToMachine": func(data url.Values) (any, error) {
			return c.AvailableNumbers.MachineToMachine.GetPage(ctx, "CountryCode", data)
		},
		"ListAvailablePhoneNumberMobile": func(data url.Values) (any, error) { return c.AvailableNumbers.Mobile.GetPage(ctx, "CountryCode", data) },
		"ListAvailablePhoneNumberNational": func(data url.Values) (any, error) {
			return c.AvailableNumbers.National.GetPage(ctx, "CountryCode", data)
		},
		"ListAvailablePhoneNumberSharedCost": func(data url.Values) (any, error) {
			return c.AvailableNumbers.SharedCost.GetPage(ctx, "CountryCode", data)
		},
		"ListAvailablePhoneNumberCountry": func(data url.Values) (any, error) { return c.AvailableNumbers.SupportedCountries.GetPage(ctx, data) },
		"FetchAvailablePhoneNumberCountry": func(url.Values) (any, error) {
			return c.AvailableNumbers.SupportedCountries.GetCountry(ctx, "CountryCode")
		},
		"ListAvailablePhoneNumberTollFree": func(data url.Values) (any, error) {
			return c.AvailableNumbers.TollFree.GetPage(ctx, "CountryCode", data)
		},
		"ListAvailablePhoneNumberVoip": func(data url.Values) (any, error) { return c.AvailableNumbers.VoIP.GetPage(ctx, "CountryCode", data) },

		"FetchBalance": func(url.Values) (any, error) { return c.Balance.Get(ctx) },

		"CreateCall":                  func(data url.Values) (any, error) { return c.Calls.Create(ctx, data) },
		"CreatePayments":              func(data url.Values) (any, error) { return c.Calls.CreatePayment(ctx, "CallSid", data) },
		"CreateRealtimeTranscription": func(data url.Values) (any, error) { return c.Calls.CreateRealtimeTranscription(ctx, "CallSid", data) },
		"CreateCallRecording":         func(data url.Values) (any, error) { return c.Calls.CreateRecording(ctx, "CallSid", data) },
		"CreateSiprec":                func(data url.Values) (any, error) { return c.Calls.CreateSIPREC(ctx, "CallSid", data) },
		"CreateStream":                func(data url.Values) (any, error) { return c.Calls.CreateStream(ctx, "CallSid", data) },
		"CreateUserDefinedMessage":    func(data url.Values) (any, error) { return c.Calls.CreateUserDefinedMessage(ctx, "CallSid", data) },
		"CreateUserDefinedMessageSubscription": func(data url.Values) (any, error) {
			return c.Calls.CreateUserDefinedMessageSubscription(ctx, "CallSid", data)
		},
		"DeleteCall":          func(url.Values) (any, error) { return nil, c.Calls.Delete(ctx, "Sid") },
		"DeleteCallRecording": func(url.Values) (any, error) { return nil, c.Calls.DeleteRecording(ctx, "CallSid", "Sid") },
		"DeleteUserDefinedMessageSubscription": func(url.Values) (any, error) {
			return nil, c.Calls.DeleteUserDefinedMessageSubscription(ctx, "CallSid", "Sid")
		},
		"FetchCall":             func(url.Values) (any, error) { return c.Calls.Get(ctx, "Sid") },
		"ListCallRecording":     func(data url.Values) (any, error) { return c.Calls.GetCallRecordings(ctx, "CallSid", data) },
		"ListCallEvent":         func(data url.Values) (any, error) { return c.Calls.GetEvents(ctx, "CallSid", data) },
		"FetchCallNotification": func(url.Values) (any, error) { return c.Calls.GetNotification(ctx, "CallSid", "Sid") },
		"ListCallNotification":  func(data url.Values) (any, error) { return c.Calls.GetNotifications(ctx, "CallSid", data) },
		"ListCall":              func(data url.Values) (any, error) { return c.Calls.GetPage(ctx, data) },
		"FetchCallRecording":    func(url.Values) (any, error) { return c.Calls.GetRecording(ctx, "CallSid", "Sid") },
		"UpdateCall":            func(data url.Values) (any, error) { return c.Calls.Update(ctx, "Sid", data) },
		"UpdatePayments":        func(data url.Values) (any, error) { return c.Calls.UpdatePayment(ctx, "CallSid", "Sid", data) },
		"UpdateRealtimeTranscription": func(data url.Values) (any, error) {
			return c.Calls.UpdateRealtimeTranscription(ctx, "CallSid", "Sid", data)
		},
		"UpdateCallRecording": func(data url.Values) (any, error) { return c.Calls.UpdateRecording(ctx, "CallSid", "Sid", data) },
		"UpdateSiprec":        func(data url.Values) (any, error) { return c.Calls.UpdateSIPREC(ctx, "CallSid", "Sid", data) },
		"UpdateStream":        func(data url.Values) (any, error) { return c.Calls.UpdateStream(ctx, "CallSid", "Sid", data) },

		"DeleteConferenceRecording": func(url.Values) (any, error) { return nil, c.Conferences.DeleteRecording(ctx, "ConferenceSid", "Sid") },
		"FetchConference":           func(url.Values) (any, error) { return c.Conferences.Get(ctx, "Sid") },
		"ListConference":            func(data url.Values) (any, error) { return c.Conferences.GetPage(ctx, data) },
		"FetchConferenceRecording":  func(url.Values) (any, error) { return c.Conferences.GetRecording(ctx, "ConferenceSid", "Sid") },
		"ListConferenceRecording":   func(data url.Values) (any, error) { return c.Conferences.GetRecordings(ctx, "ConferenceSid", data) },

		"CreateParticipant": func(data url.Values) (any, error) { return participants.Create(ctx, data) },
		"DeleteParticipant": func(url.Values) (any, error) { return nil, participants.Delete(ctx, "CallSid") },
		"FetchParticipant":  func(url.Values) (any, error) { return participants.Get(ctx, "CallSid") },
		"ListParticipant":   func(data url.Values) (any, error) { return participants.GetPage(ctx, data) },
		"UpdateParticipant": func(data url.Values) (any, error) { return participants.Update(ctx, "CallSid", data) },

		"UpdateConference": func(data url.Values) (any, error) { return c.Conferences.Update(ctx, "Sid", data) },
		"UpdateConferenceRecording": func(data url.Values) (any, error) {
			return c.Conferences.UpdateRecording(ctx, "ConferenceSid", "Sid", data)
		},

		"DeleteConnectApp": func(url.Values) (any, error) { return nil, c.ConnectApps.Delete(ctx, "Sid") },
		"FetchConnectApp":  func(url.Values) (any, error) { return c.ConnectApps.Get(ctx, "Sid") },
		"ListConnectApp":   func(data url.Values) (any, error) { return c.ConnectApps.GetPage(ctx, data) },
		"UpdateConnectApp": func(data url.Values) (any, error) { return c.ConnectApps.Update(ctx, "Sid", data) },

		"CreateIncomingPhoneNumberAssignedAddOn": func(data url.Values) (any, error) { return assignments.Create(ctx, data) },
		"DeleteIncomingPhoneNumberAssignedAddOn": func(url.Values) (any, error) { return nil, assignments.Delete(ctx, "Sid") },

		"FetchIncomingPhoneNumberAssignedAddOnExtension": func(url.Values) (any, error) { return extensions.Get(ctx, "Sid") },
		"ListIncomingPhoneNumberAssignedAddOnExtension":  func(data url.Values) (any, error) { return extensions.GetPage(ctx, data) },

		"FetchIncomingPhoneNumberAssignedAddOn": func(url.Values) (any, error) { return assignments.Get(ctx, "Sid") },
		"ListIncomingPhoneNumberAssignedAddOn":  func(data url.Values) (any, error) { return assignments.GetPage(ctx, data) },

		"CreateIncomingPhoneNumber": func(data url.Values) (any, error) { return c.IncomingNumbers.Create(ctx, data) },
		"FetchIncomingPhoneNumber":  func(url.Values) (any, error) { return c.IncomingNumbers.Get(ctx, "Sid") },
		"ListIncomingPhoneNumber":   func(data url.Values) (any, error) { return c.IncomingNumbers.GetPage(ctx, data) },

		"CreateIncomingPhoneNumberLocal": func(data url.Values) (any, error) { return c.IncomingNumbers.Local.Create(ctx, data) },
		"ListIncomingPhoneNumberLocal":   func(data url.Values) (any, error) { return c.IncomingNumbers.Local.GetPage(ctx, data) },

		"CreateIncomingPhoneNumberMobile": func(data url.Values) (any, error) { return c.IncomingNumbers.Mobile.Create(ctx, data) },
		"ListIncomingPhoneNumberMobile":   func(data url.Values) (any, error) { return c.IncomingNumbers.Mobile.GetPage(ctx, data) },

		"DeleteIncomingPhoneNumber": func(url.Values) (any, error) { return nil, c.IncomingNumbers.Release(ctx, "Sid") },

		"CreateIncomingPhoneNumberTollFree": func(data url.Values) (any, error) { return c.IncomingNumbers.TollFree.Create(ctx, data) },
		"ListIncomingPhoneNumberTollFree":   func(data url.Values) (any, error) { return c.IncomingNumbers.TollFree.GetPage(ctx, data) },

		"UpdateIncomingPhoneNumber": func(data url.Values) (any, error) { return c.IncomingNumbers.Update(ctx, "Sid", data) },

		"CreateNewKey": func(data url.Values) (any, error) { return c.Keys.Create(ctx, data) },
		"DeleteKey":    func(url.Values) (any, error) { return nil, c.Keys.Delete(ctx, "Sid") },
		"FetchKey":     func(url.Values) (any, error) { return c.Keys.Get(ctx, "Sid") },
		"ListKey":      func(data url.Values) (any, error) { return c.Keys.GetPage(ctx, data) },
		"UpdateKey":    func(data url.Values) (any, error) { return c.Keys.Update(ctx, "Sid", data) },

		"DeleteMedia": func(url.Values) (any, error) { return nil, c.Media.Delete(ctx, "MessageSid", "Sid") },
		"FetchMedia":  func(url.Values) (any, error) { return c.Media.Get(ctx, "MessageSid", "Sid") },
		"ListMedia":   func(data url.Values) (any, error) { return c.Media.GetPage(ctx, "MessageSid", data) },

		"CreateMessage": func(data url.Values) (any, error) { return c.Messages.Create(ctx, data) },
		"CreateMessageFeedback": func(data url.Values) (any, error) {
			return c.Messages.CreateFeedback(ctx, "MessageSid", data.Get("Outcome"))
		},
		"DeleteMessage": func(url.Values) (any, error) { return nil, c.Messages.Delete(ctx, "Sid") },
		"FetchMessage":  func(url.Values) (any, error) { return c.Messages.Get(ctx, "Sid") },
		"ListMessage":   func(data url.Values) (any, error) { return c.Messages.GetPage(ctx, data) },
		"UpdateMessage": func(data url.Values) (any, error) { return c.Messages.Update(ctx, "Sid", data) },

		"FetchNotification": func(url.Values) (any, error) { return c.Notifications.Get(ctx, "Sid") },
		"ListNotification":  func(data url.Values) (any, error) { return c.Notifications.GetPage(ctx, data) },

		"CreateValidationRequest": func(data url.Values) (any, error) { return c.OutgoingCallerIDs.Create(ctx, data) },
		"DeleteOutgoingCallerId":  func(url.Values) (any, error) { return nil, c.OutgoingCallerIDs.Delete(ctx, "Sid") },
		"FetchOutgoingCallerId":   func(url.Values) (any, error) { return c.OutgoingCallerIDs.Get(ctx, "Sid") },
		"ListOutgoingCallerId":    func(data url.Values) (any, error) { return c.OutgoingCallerIDs.GetPage(ctx, data) },
		"UpdateOutgoingCallerId":  func(data url.Values) (any, error) { return c.OutgoingCallerIDs.Update(ctx, "Sid", data) },

		"CreateQueue": func(data url.Values) (any, error) { return c.Queues.Create(ctx, data) },
		"DeleteQueue": func(url.Values) (any, error) { return nil, c.Queues.Delete(ctx, "Sid") },
		"FetchQueue":  func(url.Values) (any, error) { return c.Queues.Get(ctx, "Sid") },
		"ListQueue":   func(data url.Values) (any, error) { return c.Queues.GetPage(ctx, data) },

		"FetchMember":  func(url.Values) (any, error) { return members.Get(ctx, "CallSid") },
		"ListMember":   func(data url.Values) (any, error) { return members.GetPage(ctx, data) },
		"UpdateMember": func(data url.Values) (any, error) { return members.Update(ctx, "CallSid", data) },

		"UpdateQueue": func(data url.Values) (any, error) { return c.Queues.Update(ctx, "Sid", data) },

		"DeleteRecordingAddOnResult": func(url.Values) (any, error) { return nil, results.Delete(ctx, "Sid") },
		"FetchRecordingAddOnResult":  func(url.Values) (any, error) { return results.Get(ctx, "Sid") },
		"ListRecordingAddOnResult":   func(data url.Values) (any, error) { return results.GetPage(ctx, data) },

		"DeleteRecordingAddOnResultPayload":    func(url.Values) (any, error) { return nil, payloads.Delete(ctx, "Sid") },
		"FetchRecordingAddOnResultPayload":     func(url.Values) (any, error) { return payloads.Get(ctx, "Sid") },
		"FetchRecordingAddOnResultPayloadData": func(url.Values) (any, error) { return payloads.GetData(ctx, "PayloadSid") },
		"ListRecordingAddOnResultPayload":      func(data url.Values) (any, error) { return payloads.GetPage(ctx, data) },

		"DeleteRecording": func(url.Values) (any, error) { return nil, c.Recordings.Delete(ctx, "Sid") },
		"DeleteRecordingTranscription": func(url.Values) (any, error) {
			return nil, c.Recordings.DeleteTranscription(ctx, "RecordingSid", "Sid")
		},
		"FetchRecording":              func(url.Values) (any, error) { return c.Recordings.Get(ctx, "Sid") },
		"ListRecording":               func(data url.Values) (any, error) { return c.Recordings.GetPage(ctx, data) },
		"FetchRecordingTranscription": func(url.Values) (any, error) { return c.Recordings.GetTranscription(ctx, "RecordingSid", "Sid") },
		"ListRecordingTranscription":  func(data url.Values) (any, error) { return c.Recordings.GetTranscriptions(ctx, "RecordingSid", data) },

		"CreateSipCredentialList": func(data url.Values) (any, error) { return c.SIP.CredentialLists.Create(ctx, data) },

		"CreateSipCredential": func(data url.Values) (any, error) { return credentials.Create(ctx, data) },
		"DeleteSipCredential": func(url.Values) (any, error) { return nil, credentials.Delete(ctx, "Sid") },
		"FetchSipCredential":  func(url.Values) (any, error) { return credentials.Get(ctx, "Sid") },
		"ListSipCredential":   func(data url.Values) (any, error) { return credentials.GetPage(ctx, data) },
		"UpdateSipCredential": func(data url.Values) (any, error) { return credentials.Update(ctx, "Sid", data) },

		"DeleteSipCredentialList": func(url.Values) (any, error) { return nil, c.SIP.CredentialLists.Delete(ctx, "Sid") },
		"FetchSipCredentialList":  func(url.Values) (any, error) { return c.SIP.CredentialLists.Get(ctx, "Sid") },
		"ListSipCredentialList":   func(data url.Values) (any, error) { return c.SIP.CredentialLists.GetPage(ctx, data) },
		"UpdateSipCredentialList": func(data url.Values) (any, error) { return c.SIP.CredentialLists.Update(ctx, "Sid", data) },

		"CreateSipAuthCallsCredentialListMapping": func(data url.Values) (any, error) { return callCredentials.Create(ctx, data) },
		"DeleteSipAuthCallsCredentialListMapping": func(url.Values) (any, error) { return nil, callCredentials.Delete(ctx, "Sid") },
		"FetchSipAuthCallsCredentialListMapping":  func(url.Values) (any, error) { return callCredentials.Get(ctx, "Sid") },
		"ListSipAuthCallsCredentialListMapping":   func(data url.Values) (any, error) { return callCredentials.GetPage(ctx, data) },

		"CreateSipAuthCallsIpAccessControlListMapping": func(data url.Values) (any, error) { return callIPs.Create(ctx, data) },
		"DeleteSipAuthCallsIpAccessControlListMapping": func(url.Values) (any, error) { return nil, callIPs.Delete(ctx, "Sid") },
		"FetchSipAuthCallsIpAccessControlListMapping":  func(url.Values) (any, error) { return callIPs.Get(ctx, "Sid") },
		"ListSipAuthCallsIpAccessControlListMapping":   func(data url.Values) (any, error) { return callIPs.GetPage(ctx, data) },

		"CreateSipAuthRegistrationsCredentialListMapping": func(data url.Values) (any, error) { return registrations.Create(ctx, data) },
		"DeleteSipAuthRegistrationsCredentialListMapping": func(url.Values) (any, error) { return nil, registrations.Delete(ctx, "Sid") },
		"FetchSipAuthRegistrationsCredentialListMapping":  func(url.Values) (any, error) { return registrations.Get(ctx, "Sid") },
		"ListSipAuthRegistrationsCredentialListMapping":   func(data url.Values) (any, error) { return registrations.GetPage(ctx, data) },

		"CreateSipDomain": func(data url.Values) (any, error) { return domains.Create(ctx, data) },

		"CreateSipCredentialListMapping": func(data url.Values) (any, error) { return credentialMappings.Create(ctx, data) },
		"DeleteSipCredentialListMapping": func(url.Values) (any, error) { return nil, credentialMappings.Delete(ctx, "Sid") },
		"FetchSipCredentialListMapping":  func(url.Values) (any, error) { return credentialMappings.Get(ctx, "Sid") },
		"ListSipCredentialListMapping":   func(data url.Values) (any, error) { return credentialMappings.GetPage(ctx, data) },

		"DeleteSipDomain": func(url.Values) (any, error) { return nil, domains.Delete(ctx, "Sid") },
		"FetchSipDomain":  func(url.Values) (any, error) { return domains.Get(ctx, "Sid") },
		"ListSipDomain":   func(data url.Values) (any, error) { return domains.GetPage(ctx, data) },

		"CreateSipIpAccessControlListMapping": func(data url.Values) (any, error) { return ipMappings.Create(ctx, data) },
		"DeleteSipIpAccessControlListMapping": func(url.Values) (any, error) { return nil, ipMappings.Delete(ctx, "Sid") },
		"FetchSipIpAccessControlListMapping":  func(url.Values) (any, error) { return ipMappings.Get(ctx, "Sid") },
		"ListSipIpAccessControlListMapping":   func(data url.Values) (any, error) { return ipMappings.GetPage(ctx, data) },

		"UpdateSipDomain": func(data url.Values) (any, error) { return domains.Update(ctx, "Sid", data) },

		"CreateSipIpAccessControlList": func(data url.Values) (any, error) { return c.SIP.IPAccessControlLists.Create(ctx, data) },
		"DeleteSipIpAccessControlList": func(url.Values) (any, error) { return nil, c.SIP.IPAccessControlLists.Delete(ctx, "Sid") },
		"FetchSipIpAccessControlList":  func(url.Values) (any, error) { return c.SIP.IPAccessControlLists.Get(ctx, "Sid") },
		"ListSipIpAccessControlList":   func(data url.Values) (any, error) { return c.SIP.IPAccessControlLists.GetPage(ctx, data) },

		"CreateSipIpAddress": func(data url.Values) (any, error) { return ips.Create(ctx, data) },
		"DeleteSipIpAddress": func(url.Values) (any, error) { return nil, ips.Delete(ctx, "Sid") },
		"FetchSipIpAddress":  func(url.Values) (any, error) { return ips.Get(ctx, "Sid") },
		"ListSipIpAddress":   func(data url.Values) (any, error) { return ips.GetPage(ctx, data) },
		"UpdateSipIpAddress": func(data url.Values) (any, error) { return ips.Update(ctx, "Sid", data) },

		"UpdateSipIpAccessControlList": func(data url.Values) (any, error) { return c.SIP.IPAccessControlLists.Update(ctx, "Sid", data) },

		"FetchShortCode":  func(url.Values) (any, error) { return c.ShortCodes.Get(ctx, "Sid") },
		"ListShortCode":   func(data url.Values) (any, error) { return c.ShortCodes.GetPage(ctx, data) },
		"UpdateShortCode": func(data url.Values) (any, error) { return c.ShortCodes.Update(ctx, "Sid", data) },

		"CreateNewSigningKey": func(data url.Values) (any, error) { return c.SigningKeys.Create(ctx, data) },
		"DeleteSigningKey":    func(url.Values) (any, error) { return nil, c.SigningKeys.Delete(ctx, "Sid") },
		"FetchSigningKey":     func(url.Values) (any, error) { return c.SigningKeys.Get(ctx, "Sid") },
		"ListSigningKey":      func(data url.Values) (any, error) { return c.SigningKeys.GetPage(ctx, data) },
		"UpdateSigningKey":    func(data url.Values) (any, error) { return c.SigningKeys.Update(ctx, "Sid", data) },

		"CreateToken": func(data url.Values) (any, error) { return c.Tokens.Create(ctx, data) },

		"DeleteTranscription": func(url.Values) (any, error) { return nil, c.Transcriptions.Delete(ctx, "Sid") },
		"FetchTranscription":  func(url.Values) (any, error) { return c.Transcriptions.Get(ctx, "Sid") },
		"ListTranscription":   func(data url.Values) (any, error) { return c.Transcriptions.GetPage(ctx, data) },

		"ListUsageRecordAllTime":   func(data url.Values) (any, error) { return c.Usage.Records.AllTime.GetPage(ctx, data) },
		"ListUsageRecordDaily":     func(data url.Values) (any, error) { return c.Usage.Records.Daily.GetPage(ctx, data) },
		"ListUsageRecord":          func(data url.Values) (any, error) { return c.Usage.Records.GetPage(ctx, data) },
		"ListUsageRecordLastMonth": func(data url.Values) (any, error) { return c.Usage.Records.LastMonth.GetPage(ctx, data) },
		"ListUsageRecordMonthly":   func(data url.Values) (any, error) { return c.Usage.Records.Monthly.GetPage(ctx, data) },
		"ListUsageRecordThisMonth": func(data url.Values) (any, error) { return c.Usage.Records.ThisMonth.GetPage(ctx, data) },
		"ListUsageRecordToday":     func(data url.Values) (any, error) { return c.Usage.Records.Today.GetPage(ctx, data) },
		"ListUsageRecordYearly":    func(data url.Values) (any, error) { return c.Usage.Records.Yearly.GetPage(ctx, data) },
		"ListUsageRecordYesterday": func(data url.Values) (any, error) { return c.Usage.Records.Yesterday.GetPage(ctx, data) },

		"CreateUsageTrigger": func(data url.Values) (any, error) { return c.Usage.Triggers.Create(ctx, data) },
		"DeleteUsageTrigger": func(url.Values) (any, error) { return nil, c.Usage.Triggers.Delete(ctx, "Sid") },
		"FetchUsageTrigger":  func(url.Values) (any, error) { return c.Usage.Triggers.Get(ctx, "Sid") },
		"ListUsageTrigger":   func(data url.Values) (any, error) { return c.Usage.Triggers.GetPage(ctx, data) },
		"UpdateUsageTrigger": func(data url.Values) (any, error) { return c.Usage.Triggers.Update(ctx, "Sid", data) },
	}
}
