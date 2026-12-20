package voiceml

import (
	"context"
	"net/url"
)

// ApplicationsService is the /Applications resource group — CRUD on stored
// TwiML+callback bundles dispatched by `<Dial><Application>`.
type ApplicationsService struct{ c *Client }

// Application is a stored TwiML+callback bundle. MessageStatusCallback is
// the per-message delivery-receipt URL for SMS sent via the application;
// SmsStatusCallback is its legacy alias. The Sms* URL fields are the inbound
// SMS webhook configuration.
type Application struct {
	Sid                   *string `json:"sid"`
	AccountSid            *string `json:"account_sid"`
	FriendlyName          *string `json:"friendly_name"`
	APIVersion            *string `json:"api_version"`
	VoiceURL              *string `json:"voice_url"`
	VoiceMethod           *string `json:"voice_method,omitempty"`
	VoiceFallbackURL      *string `json:"voice_fallback_url,omitempty"`
	VoiceFallbackMethod   *string `json:"voice_fallback_method,omitempty"`
	VoiceCallerIDLookup   *bool   `json:"voice_caller_id_lookup"`
	StatusCallback        *string `json:"status_callback,omitempty"`
	StatusCallbackMethod  *string `json:"status_callback_method,omitempty"`
	MessageStatusCallback *string `json:"message_status_callback,omitempty"`
	SmsStatusCallback     *string `json:"sms_status_callback,omitempty"`
	SMSURL                *string `json:"sms_url,omitempty"`
	SMSMethod             *string `json:"sms_method,omitempty"`
	SMSFallbackURL        *string `json:"sms_fallback_url,omitempty"`
	SMSFallbackMethod     *string `json:"sms_fallback_method,omitempty"`
	DateCreated           *string `json:"date_created"`
	DateUpdated           *string `json:"date_updated"`
	URI                   *string `json:"uri"`
	// PublicApplicationConnectEnabled is the Twilio Connect marketplace
	// flag; nil when the server sends null.
	PublicApplicationConnectEnabled *bool `json:"public_application_connect_enabled"`
}

// ApplicationList is the paginated /Applications list response.
type ApplicationList struct {
	Page
	Applications []Application `json:"applications"`
}

// ApplicationParams is shared between create and update — every field
// optional, only set ones are sent. For create, the spec does not require
// any particular field; the server applies defaults. StatusCallbackEvent
// is request-only: the server does not echo it on the Application. The
// Sms* fields configure the inbound-SMS webhook; SmsStatusCallback is the
// legacy per-message delivery-receipt alias of MessageStatusCallback.
type ApplicationParams struct {
	FriendlyName                    *string `form:"FriendlyName"`
	VoiceURL                        *string `form:"VoiceUrl"`
	VoiceMethod                     *string `form:"VoiceMethod"`
	VoiceFallbackURL                *string `form:"VoiceFallbackUrl"`
	VoiceFallbackMethod             *string `form:"VoiceFallbackMethod"`
	VoiceCallerIDLookup             *bool   `form:"VoiceCallerIdLookup"`
	StatusCallback                  *string `form:"StatusCallback"`
	StatusCallbackMethod            *string `form:"StatusCallbackMethod"`
	StatusCallbackEvent             *string `form:"StatusCallbackEvent"`
	MessageStatusCallback           *string `form:"MessageStatusCallback"`
	SmsStatusCallback               *string `form:"SmsStatusCallback"`
	SmsURL                          *string `form:"SmsUrl"`
	SmsMethod                       *string `form:"SmsMethod"`
	SmsFallbackURL                  *string `form:"SmsFallbackUrl"`
	SmsFallbackMethod               *string `form:"SmsFallbackMethod"`
	PublicApplicationConnectEnabled *bool   `form:"PublicApplicationConnectEnabled"`
}

func (p ApplicationParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "FriendlyName", p.FriendlyName)
	setStringP(v, "VoiceUrl", p.VoiceURL)
	setStringP(v, "VoiceMethod", p.VoiceMethod)
	setStringP(v, "VoiceFallbackUrl", p.VoiceFallbackURL)
	setStringP(v, "VoiceFallbackMethod", p.VoiceFallbackMethod)
	setBoolP(v, "VoiceCallerIdLookup", p.VoiceCallerIDLookup)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	setStringP(v, "StatusCallbackEvent", p.StatusCallbackEvent)
	setStringP(v, "MessageStatusCallback", p.MessageStatusCallback)
	setStringP(v, "SmsStatusCallback", p.SmsStatusCallback)
	setStringP(v, "SmsUrl", p.SmsURL)
	setStringP(v, "SmsMethod", p.SmsMethod)
	setStringP(v, "SmsFallbackUrl", p.SmsFallbackURL)
	setStringP(v, "SmsFallbackMethod", p.SmsFallbackMethod)
	setBoolP(v, "PublicApplicationConnectEnabled", p.PublicApplicationConnectEnabled)
	return v
}

// ListApplicationsParams are the filter / pagination query params for GET /Applications.
type ListApplicationsParams struct {
	FriendlyName string
	Page         *int
	PageSize     *int
	PageToken    string
}

func (p ListApplicationsParams) query() url.Values {
	v := url.Values{}
	setString(v, "FriendlyName", p.FriendlyName)
	setIntP(v, "Page", p.Page)
	setIntP(v, "PageSize", p.PageSize)
	setString(v, "PageToken", p.PageToken)
	return v
}

// Create makes a new application. POST /Applications.
func (s *ApplicationsService) Create(ctx context.Context, params ApplicationParams) (*Application, error) {
	var out Application
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Applications"),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns all applications for this account. GET /Applications.
func (s *ApplicationsService) List(ctx context.Context, params ListApplicationsParams) (*ApplicationList, error) {
	var out ApplicationList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Applications"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Iterate walks every application lazily, following each page's
// next_page_uri. See Pager.
func (s *ApplicationsService) Iterate(ctx context.Context, params ListApplicationsParams) *Pager[Application] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Applications"), query: params.query()},
		func(l *ApplicationList) ([]Application, PageLinks) { return l.Applications, l.Page })
}

// Get fetches an application by SID. GET /Applications/{sid}.
func (s *ApplicationsService) Get(ctx context.Context, applicationSid string) (*Application, error) {
	var out Application
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Applications", applicationSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes one or more fields on an existing application.
// POST /Applications/{sid}. Only set fields are touched.
func (s *ApplicationsService) Update(ctx context.Context, applicationSid string, params ApplicationParams) (*Application, error) {
	var out Application
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Applications", applicationSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes an application. DELETE /Applications/{sid}.
func (s *ApplicationsService) Delete(ctx context.Context, applicationSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Applications", applicationSid),
	}, nil)
}
