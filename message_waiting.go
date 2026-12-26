package voiceml

import (
	"context"
	"net/url"
)

// SIP Domain MessageWaiting (/2010-04-01/Accounts/{AccountSid}/SIP/Domains/{DomainSid}/MessageWaiting/{Username}.json,
// VoiceML extension #833): the voicemail counts that light a registered SIP
// phone's message-waiting lamp (RFC 3842). The application that owns the
// mailbox reports NewMessages and OldMessages; the platform stores them and
// publishes a message-summary to the SIP edge. Twilio has no message-waiting
// indication for SIP registrations.

// SIPMessageWaiting is one SIP Domain user's stored voicemail counts.
// MessagesWaiting is true when NewMessages > 0 (the lamp is on).
type SIPMessageWaiting struct {
	AccountSid      *string `json:"account_sid"`
	DomainSid       *string `json:"domain_sid"`
	Username        *string `json:"username"`
	NewMessages     *int    `json:"new_messages"`
	OldMessages     *int    `json:"old_messages"`
	MessagesWaiting *bool   `json:"messages_waiting"`
	DateUpdated     *string `json:"date_updated"`
	URI             *string `json:"uri"`
}

// UpdateSIPMessageWaitingParams is the form body for
// POST .../SIP/Domains/{DomainSid}/MessageWaiting/{Username}.json. At least
// one count must be set; each is a whole number from 0 to 99999. An omitted
// count keeps its stored value (0 the first time).
type UpdateSIPMessageWaitingParams struct {
	NewMessages *int `form:"NewMessages"`
	OldMessages *int `form:"OldMessages"`
}

func (p UpdateSIPMessageWaitingParams) form() url.Values {
	v := url.Values{}
	setInt(v, "NewMessages", p.NewMessages)
	setInt(v, "OldMessages", p.OldMessages)
	return v
}

// FetchMessageWaiting retrieves a SIP domain user's voicemail counts. A user
// with no reported counts answers 404 (APIError 20404).
func (s *SIPDomainsService) FetchMessageWaiting(ctx context.Context, domainSid, username string) (*SIPMessageWaiting, error) {
	var out SIPMessageWaiting
	if err := s.c.t.do(ctx, requestOpts{
		method: "GET", path: s.c.pathf("SIP", "Domains", domainSid, "MessageWaiting", username),
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateMessageWaiting stores a SIP domain user's voicemail counts and
// publishes them to the SIP edge. It answers 201 on the user's first report
// and 200 after. Name at least one count; NewMessages is checked before
// OldMessages for range errors (APIError 20001).
func (s *SIPDomainsService) UpdateMessageWaiting(ctx context.Context, domainSid, username string, params UpdateSIPMessageWaitingParams) (*SIPMessageWaiting, error) {
	var out SIPMessageWaiting
	if err := s.c.t.do(ctx, requestOpts{
		method: "POST", path: s.c.pathf("SIP", "Domains", domainSid, "MessageWaiting", username), form: params.form(),
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMessageWaiting forgets a SIP domain user's counts and publishes zero
// counts, turning the lamp off. A user with no reported counts answers 404.
func (s *SIPDomainsService) DeleteMessageWaiting(ctx context.Context, domainSid, username string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE", path: s.c.pathf("SIP", "Domains", domainSid, "MessageWaiting", username),
	}, nil)
}
