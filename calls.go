package voiceml

import (
	"context"
	"net/url"
	"strconv"
)

// CallsService is the /Calls resource group plus per-call sub-resources
// (Recordings, Streams, Siprec, Transcriptions, Payments, Notifications,
// Events, UserDefinedMessages). Streams, Siprec and Transcriptions are
// start/stop only: the server does not list or fetch them.
type CallsService struct{ c *Client }

// Call is a Twilio-compatible Call resource.
type Call struct {
	Sid             *string           `json:"sid"`
	AccountSid      *string           `json:"account_sid"`
	APIVersion      *string           `json:"api_version"`
	To              *string           `json:"to,omitempty"`
	ToFormatted     *string           `json:"to_formatted,omitempty"`
	From            *string           `json:"from,omitempty"`
	FromFormatted   *string           `json:"from_formatted,omitempty"`
	ParentCallSid   *string           `json:"parent_call_sid,omitempty"`
	CallerName      *string           `json:"caller_name,omitempty"`
	StirVerstat     *string           `json:"stir_verstat,omitempty"`
	ForwardedFrom   *string           `json:"forwarded_from,omitempty"`
	Status          CallStatus        `json:"status"`
	Direction       *CallDirection    `json:"direction"`
	AnsweredBy      *AnsweredBy       `json:"answered_by,omitempty"`
	StartTime       *string           `json:"start_time,omitempty"`
	EndTime         *string           `json:"end_time,omitempty"`
	Duration        *string           `json:"duration,omitempty"`
	Price           *string           `json:"price,omitempty"`
	PriceUnit       *string           `json:"price_unit,omitempty"`
	PhoneNumberSid  *string           `json:"phone_number_sid,omitempty"`
	Annotation      *string           `json:"annotation,omitempty"`
	GroupSid        *string           `json:"group_sid,omitempty"`
	QueueTime       *string           `json:"queue_time,omitempty"`
	TrunkSid        *string           `json:"trunk_sid,omitempty"`
	DateCreated     *string           `json:"date_created"`
	DateUpdated     *string           `json:"date_updated"`
	URI             *string           `json:"uri"`
	SubresourceURIs map[string]string `json:"subresource_uris,omitempty"`
}

// CallList is the paginated /Calls list response.
type CallList struct {
	Page
	Calls []Call `json:"calls"`
}

// CreateCallParams is the body for POST /Calls. To and From are required;
// set exactly one of URL / Twiml / ApplicationSid (Twiml wins if multiple
// are set — the Twilio-compatible precedence). TimeLimit is the max call
// duration in seconds: an explicit 0 or a value above 14400 is rejected
// server-side, a negative value disables the limit, and omitted keeps the
// 4-hour default cap.
type CreateCallParams struct {
	To   string `form:"To"`
	From string `form:"From"`

	URL                                *string  `form:"Url"`
	Method                             *string  `form:"Method"`
	Twiml                              *string  `form:"Twiml"`
	ApplicationSid                     *string  `form:"ApplicationSid"`
	FallbackURL                        *string  `form:"FallbackUrl"`
	FallbackMethod                     *string  `form:"FallbackMethod"`
	StatusCallback                     *string  `form:"StatusCallback"`
	StatusCallbackMethod               *string  `form:"StatusCallbackMethod"`
	StatusCallbackEvent                []string `form:"StatusCallbackEvent"`
	MachineDetection                   *string  `form:"MachineDetection"`
	MachineDetectionTimeout            *int     `form:"MachineDetectionTimeout"`
	MachineDetectionSpeechThreshold    *int     `form:"MachineDetectionSpeechThreshold"`
	MachineDetectionSpeechEndThreshold *int     `form:"MachineDetectionSpeechEndThreshold"`
	MachineDetectionSilenceTimeout     *int     `form:"MachineDetectionSilenceTimeout"`
	AsyncAmdStatusCallback             *string  `form:"AsyncAmdStatusCallback"`
	AsyncAmdStatusCallbackMethod       *string  `form:"AsyncAmdStatusCallbackMethod"`
	Record                             *bool    `form:"Record"`
	RecordingStatusCallback            *string  `form:"RecordingStatusCallback"`
	RecordingStatusCallbackMethod      *string  `form:"RecordingStatusCallbackMethod"`
	RecordingStatusCallbackEvent       *string  `form:"RecordingStatusCallbackEvent"`
	RecordingChannels                  *string  `form:"RecordingChannels"`
	RecordingTrack                     *string  `form:"RecordingTrack"`
	Trim                               *string  `form:"Trim"`
	Timeout                            *int     `form:"Timeout"`
	TimeLimit                          *int     `form:"TimeLimit"`
	SendDigits                         *string  `form:"SendDigits"`
	CallerID                           *string  `form:"CallerId"`
	CallReason                         *string  `form:"CallReason"`
	CallerDisplayName                  *string  `form:"CallerDisplayName"`
	ClientNotificationURL              *string  `form:"ClientNotificationUrl"`
	SipAuthUsername                    *string  `form:"SipAuthUsername"`
	SipAuthPassword                    *string  `form:"SipAuthPassword"`
	Byoc                               *string  `form:"Byoc"`
	AsyncAmd                           *bool    `form:"AsyncAmd"`
	CallToken                          *string  `form:"CallToken"`
}

func (p CreateCallParams) form() url.Values {
	v := url.Values{}
	v.Set("To", p.To)
	v.Set("From", p.From)
	setStringP(v, "Url", p.URL)
	setStringP(v, "Method", p.Method)
	setStringP(v, "Twiml", p.Twiml)
	setStringP(v, "ApplicationSid", p.ApplicationSid)
	setStringP(v, "FallbackUrl", p.FallbackURL)
	setStringP(v, "FallbackMethod", p.FallbackMethod)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	for _, s := range p.StatusCallbackEvent {
		v.Add("StatusCallbackEvent", s)
	}
	setStringP(v, "MachineDetection", p.MachineDetection)
	setIntP(v, "MachineDetectionTimeout", p.MachineDetectionTimeout)
	setIntP(v, "MachineDetectionSpeechThreshold", p.MachineDetectionSpeechThreshold)
	setIntP(v, "MachineDetectionSpeechEndThreshold", p.MachineDetectionSpeechEndThreshold)
	setIntP(v, "MachineDetectionSilenceTimeout", p.MachineDetectionSilenceTimeout)
	setStringP(v, "AsyncAmdStatusCallback", p.AsyncAmdStatusCallback)
	setStringP(v, "AsyncAmdStatusCallbackMethod", p.AsyncAmdStatusCallbackMethod)
	setBoolP(v, "Record", p.Record)
	setStringP(v, "RecordingStatusCallback", p.RecordingStatusCallback)
	setStringP(v, "RecordingStatusCallbackMethod", p.RecordingStatusCallbackMethod)
	setStringP(v, "RecordingStatusCallbackEvent", p.RecordingStatusCallbackEvent)
	setStringP(v, "RecordingChannels", p.RecordingChannels)
	setStringP(v, "RecordingTrack", p.RecordingTrack)
	setStringP(v, "Trim", p.Trim)
	setIntP(v, "Timeout", p.Timeout)
	setIntP(v, "TimeLimit", p.TimeLimit)
	setStringP(v, "SendDigits", p.SendDigits)
	setStringP(v, "CallerId", p.CallerID)
	setStringP(v, "CallReason", p.CallReason)
	setStringP(v, "CallerDisplayName", p.CallerDisplayName)
	setStringP(v, "ClientNotificationUrl", p.ClientNotificationURL)
	setStringP(v, "SipAuthUsername", p.SipAuthUsername)
	setStringP(v, "SipAuthPassword", p.SipAuthPassword)
	setStringP(v, "Byoc", p.Byoc)
	setBoolP(v, "AsyncAmd", p.AsyncAmd)
	setStringP(v, "CallToken", p.CallToken)
	return v
}

// UpdateCallParams is the body for POST /Calls/{sid}. Three flows on the same
// endpoint:
//   - Status="completed"|"canceled" — terminate the call.
//   - Twiml=<inline> — execute inline TwiML on the live call.
//   - URL=<...> — fetch new TwiML and execute it on the live call.
type UpdateCallParams struct {
	Status               *string  `form:"Status"`
	Twiml                *string  `form:"Twiml"`
	URL                  *string  `form:"Url"`
	Method               *string  `form:"Method"`
	FallbackURL          *string  `form:"FallbackUrl"`
	FallbackMethod       *string  `form:"FallbackMethod"`
	StatusCallback       *string  `form:"StatusCallback"`
	StatusCallbackMethod *string  `form:"StatusCallbackMethod"`
	StatusCallbackEvent  []string `form:"StatusCallbackEvent"`
	TimeLimit            *int     `form:"TimeLimit"`
}

func (p UpdateCallParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "Status", p.Status)
	setStringP(v, "Twiml", p.Twiml)
	setStringP(v, "Url", p.URL)
	setStringP(v, "Method", p.Method)
	setStringP(v, "FallbackUrl", p.FallbackURL)
	setStringP(v, "FallbackMethod", p.FallbackMethod)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	for _, s := range p.StatusCallbackEvent {
		v.Add("StatusCallbackEvent", s)
	}
	setIntP(v, "TimeLimit", p.TimeLimit)
	return v
}

// ListCallsParams are the filter / pagination query params for GET /Calls.
// StartTimeLt / StartTimeGt map to the "StartTime<" / "StartTime>" query
// keys (and EndTimeLt / EndTimeGt to "EndTime<" / "EndTime>").
type ListCallsParams struct {
	To            string
	From          string
	Status        string
	ParentCallSid string
	StartTime     string
	StartTimeLt   string
	StartTimeGt   string
	EndTime       string
	EndTimeLt     string
	EndTimeGt     string
	Page          *int
	PageSize      *int
	PageToken     string
}

func (p ListCallsParams) query() url.Values {
	v := url.Values{}
	setString(v, "To", p.To)
	setString(v, "From", p.From)
	setString(v, "Status", p.Status)
	setString(v, "ParentCallSid", p.ParentCallSid)
	setString(v, "StartTime", p.StartTime)
	setString(v, "StartTime<", p.StartTimeLt)
	setString(v, "StartTime>", p.StartTimeGt)
	setString(v, "EndTime", p.EndTime)
	setString(v, "EndTime<", p.EndTimeLt)
	setString(v, "EndTime>", p.EndTimeGt)
	setIntP(v, "Page", p.Page)
	setIntP(v, "PageSize", p.PageSize)
	setString(v, "PageToken", p.PageToken)
	return v
}

// ListPageParams are shared Page / PageSize / PageToken query params for list endpoints.
type ListPageParams struct {
	Page      *int
	PageSize  *int
	PageToken string
}

func (p ListPageParams) query() url.Values {
	v := url.Values{}
	setIntP(v, "Page", p.Page)
	setIntP(v, "PageSize", p.PageSize)
	setString(v, "PageToken", p.PageToken)
	return v
}

// Create originates a new outbound call. POST /Calls.
func (s *CallsService) Create(ctx context.Context, params CreateCallParams) (*Call, error) {
	var out Call
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls"),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a page of calls matching the supplied filters. GET /Calls.
func (s *CallsService) List(ctx context.Context, params ListCallsParams) (*CallList, error) {
	var out CallList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a single call by SID. GET /Calls/{sid}.
func (s *CallsService) Get(ctx context.Context, callSid string) (*Call, error) {
	var out Call
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update mutates a live call — terminate it, redirect it to new TwiML, or
// execute inline TwiML. POST /Calls/{sid}.
func (s *CallsService) Update(ctx context.Context, callSid string, params UpdateCallParams) (*Call, error) {
	var out Call
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a completed call. DELETE /Calls/{sid}.
func (s *CallsService) Delete(ctx context.Context, callSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Calls", callSid),
	}, nil)
}

// --- Call-scoped Recordings ---

// ListRecordings returns recordings made on this call. GET /Calls/{sid}/Recordings.
func (s *CallsService) ListRecordings(ctx context.Context, callSid string, params ListCallRecordingsParams) (*RecordingList, error) {
	var out RecordingList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid, "Recordings"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StartRecording begins a new recording on this live call. POST /Calls/{sid}/Recordings.
// Pass nil for default options.
func (s *CallsService) StartRecording(ctx context.Context, callSid string, params *StartRecordingParams) (*Recording, error) {
	var form url.Values
	if params != nil {
		form = params.form()
	}
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Recordings"),
		form:   form,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRecording fetches metadata for a recording on this call.
// GET /Calls/{sid}/Recordings/{rsid}.
func (s *CallsService) GetRecording(ctx context.Context, callSid, recordingSid string) (*Recording, error) {
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid, "Recordings", recordingSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRecording changes the state of an in-progress recording on this call:
// pause, resume, or stop. POST /Calls/{sid}/Recordings/{rsid}.
func (s *CallsService) UpdateRecording(ctx context.Context, callSid, recordingSid string, params UpdateCallRecordingParams) (*Recording, error) {
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Recordings", recordingSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRecording removes a recording from this call.
// DELETE /Calls/{sid}/Recordings/{rsid}.
func (s *CallsService) DeleteRecording(ctx context.Context, callSid, recordingSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Calls", callSid, "Recordings", recordingSid),
	}, nil)
}

// --- Streams ---

// Stream is a media-stream session on a call (REST equivalent of
// <Start><Stream>). Status is "in-progress" or "stopped".
type Stream struct {
	Sid         *string `json:"sid"`
	AccountSid  *string `json:"account_sid"`
	CallSid     *string `json:"call_sid"`
	Name        *string `json:"name,omitempty"`
	Status      string  `json:"status"`
	URI         *string `json:"uri"`
	DateUpdated *string `json:"date_updated,omitempty"`
}

// StartStreamParams is the body for POST /Calls/{sid}/Streams. URL is the
// wss:// endpoint that receives media frames.
type StartStreamParams struct {
	URL                  string  `form:"Url"`
	Track                *string `form:"Track"`
	Name                 *string `form:"Name"`
	StatusCallback       *string `form:"StatusCallback"`
	StatusCallbackMethod *string `form:"StatusCallbackMethod"`
}

func (p StartStreamParams) form() url.Values {
	v := url.Values{}
	v.Set("Url", p.URL)
	setStringP(v, "Track", p.Track)
	setStringP(v, "Name", p.Name)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	return v
}

// StopStreamParams is the body for POST /Calls/{sid}/Streams/{sid}. Only
// "stopped" is accepted.
type StopStreamParams struct {
	Status string `form:"Status"`
}

func (p StopStreamParams) form() url.Values {
	v := url.Values{}
	v.Set("Status", p.Status)
	return v
}

// StartStream opens a new wss media stream on the live call.
// POST /Calls/{sid}/Streams.
func (s *CallsService) StartStream(ctx context.Context, callSid string, params StartStreamParams) (*Stream, error) {
	var out Stream
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Streams"),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StopStream closes an active stream. If params is nil, "stopped" is sent.
// POST /Calls/{sid}/Streams/{sid}.
func (s *CallsService) StopStream(ctx context.Context, callSid, streamSid string, params *StopStreamParams) (*Stream, error) {
	body := StopStreamParams{Status: "stopped"}
	if params != nil {
		body = *params
	}
	var out Stream
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Streams", streamSid),
		form:   body.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// --- SIPREC ---

// SiprecSession is a SIPREC recording session on a call (REST equivalent
// of <Start><Siprec>). Status is "in-progress" or "stopped".
type SiprecSession struct {
	Sid         *string `json:"sid"`
	AccountSid  *string `json:"account_sid"`
	CallSid     *string `json:"call_sid"`
	Name        *string `json:"name,omitempty"`
	Status      string  `json:"status"`
	URI         *string `json:"uri"`
	DateUpdated *string `json:"date_updated,omitempty"`
}

// StartSiprecParams is the body for POST /Calls/{sid}/Siprec.
type StartSiprecParams struct {
	Name                 *string `form:"Name"`
	ConnectorName        *string `form:"ConnectorName"`
	Track                *string `form:"Track"`
	StatusCallback       *string `form:"StatusCallback"`
	StatusCallbackMethod *string `form:"StatusCallbackMethod"`
}

func (p StartSiprecParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "Name", p.Name)
	setStringP(v, "ConnectorName", p.ConnectorName)
	setStringP(v, "Track", p.Track)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	return v
}

// StopSiprecParams is the body for POST /Calls/{sid}/Siprec/{sid}. Clears
// VoiceML's session tracking only — the SRS recording continues until call
// hangup (documented mod_siprec limitation).
type StopSiprecParams struct {
	Status string `form:"Status"`
}

func (p StopSiprecParams) form() url.Values {
	v := url.Values{}
	v.Set("Status", p.Status)
	return v
}

// StartSiprec opens a new SIPREC session on the live call.
// POST /Calls/{sid}/Siprec. Pass nil for default options.
func (s *CallsService) StartSiprec(ctx context.Context, callSid string, params *StartSiprecParams) (*SiprecSession, error) {
	var form url.Values
	if params != nil {
		form = params.form()
	}
	var out SiprecSession
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Siprec"),
		form:   form,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StopSiprec stops tracking a SIPREC session. Pass nil to default to
// Status="stopped". POST /Calls/{sid}/Siprec/{sid}.
func (s *CallsService) StopSiprec(ctx context.Context, callSid, siprecSid string, params *StopSiprecParams) (*SiprecSession, error) {
	body := StopSiprecParams{Status: "stopped"}
	if params != nil {
		body = *params
	}
	var out SiprecSession
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Siprec", siprecSid),
		form:   body.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// --- Transcriptions ---

// CallTranscription is a live per-call transcription session. Transcript
// events stream via StatusCallback rather than this resource.
type CallTranscription struct {
	Sid         *string `json:"sid"`
	AccountSid  *string `json:"account_sid"`
	CallSid     *string `json:"call_sid"`
	Name        *string `json:"name,omitempty"`
	Status      string  `json:"status"`
	URI         *string `json:"uri"`
	DateUpdated *string `json:"date_updated,omitempty"`
}

// StartTranscriptionParams is the body for POST /Calls/{sid}/Transcriptions.
// SpeechModel is an engine-specific model hint (e.g. Deepgram's "nova-3").
// IntelligenceService is accepted for Twilio compatibility; VoiceML has no
// Conversation Intelligence, so a set value logs a 32655 Notification and
// the transcription proceeds.
type StartTranscriptionParams struct {
	Name                       *string `form:"Name"`
	Track                      *string `form:"Track"`
	LanguageCode               *string `form:"LanguageCode"`
	TranscriptionEngine        *string `form:"TranscriptionEngine"`
	ProfanityFilter            *bool   `form:"ProfanityFilter"`
	PartialResults             *bool   `form:"PartialResults"`
	Hints                      *string `form:"Hints"`
	SpeechModel                *string `form:"SpeechModel"`
	EnableAutomaticPunctuation *bool   `form:"EnableAutomaticPunctuation"`
	IntelligenceService        *string `form:"IntelligenceService"`
	StatusCallbackURL          *string `form:"StatusCallbackUrl"`
	StatusCallbackMethod       *string `form:"StatusCallbackMethod"`
	StatusCallbackEvents       *string `form:"StatusCallbackEvents"`
}

func (p StartTranscriptionParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "Name", p.Name)
	setStringP(v, "Track", p.Track)
	setStringP(v, "LanguageCode", p.LanguageCode)
	setStringP(v, "TranscriptionEngine", p.TranscriptionEngine)
	setBoolP(v, "ProfanityFilter", p.ProfanityFilter)
	setBoolP(v, "PartialResults", p.PartialResults)
	setStringP(v, "Hints", p.Hints)
	setStringP(v, "SpeechModel", p.SpeechModel)
	setBoolP(v, "EnableAutomaticPunctuation", p.EnableAutomaticPunctuation)
	setStringP(v, "IntelligenceService", p.IntelligenceService)
	setStringP(v, "StatusCallbackUrl", p.StatusCallbackURL)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	setStringP(v, "StatusCallbackEvents", p.StatusCallbackEvents)
	return v
}

// StopTranscriptionParams is the body for POST /Calls/{sid}/Transcriptions/{sid}.
type StopTranscriptionParams struct {
	Status string `form:"Status"`
}

func (p StopTranscriptionParams) form() url.Values {
	v := url.Values{}
	v.Set("Status", p.Status)
	return v
}

// StartTranscription opens a new live transcription session.
// POST /Calls/{sid}/Transcriptions. Pass nil for default options.
func (s *CallsService) StartTranscription(ctx context.Context, callSid string, params *StartTranscriptionParams) (*CallTranscription, error) {
	var form url.Values
	if params != nil {
		form = params.form()
	}
	var out CallTranscription
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Transcriptions"),
		form:   form,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StopTranscription ends a transcription session. Pass nil to default to
// Status="stopped". POST /Calls/{sid}/Transcriptions/{sid}.
func (s *CallsService) StopTranscription(ctx context.Context, callSid, transcriptionSid string, params *StopTranscriptionParams) (*CallTranscription, error) {
	body := StopTranscriptionParams{Status: "stopped"}
	if params != nil {
		body = *params
	}
	var out CallTranscription
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "Transcriptions", transcriptionSid),
		form:   body.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// --- Notifications / Events ---

// Notification is an alert-log entry: the TwiML document fetch or parse
// failures and verb refusals recorded against a call (error codes follow
// the Twilio-compatible error dictionary, e.g. 11200, 12100). APIVersion,
// MessageText, RequestMethod and RequestURL are empty for a notification a
// verb raised with no request of its own.
type Notification struct {
	Sid           *string `json:"sid"`
	AccountSid    *string `json:"account_sid"`
	CallSid       *string `json:"call_sid"`
	APIVersion    *string `json:"api_version"`
	ErrorCode     *string `json:"error_code"`
	Log           *string `json:"log"`
	MessageDate   *string `json:"message_date"`
	MessageText   *string `json:"message_text"`
	MoreInfo      *string `json:"more_info"`
	RequestMethod *string `json:"request_method"`
	RequestURL    *string `json:"request_url"`
	URI           *string `json:"uri"`
	DateCreated   *string `json:"date_created"`
	DateUpdated   *string `json:"date_updated"`
}

// NotificationFetch is a Notification as a single fetch returns it: the
// list fields plus the stored request / response detail, each nil when the
// server stored none (JSON null).
type NotificationFetch struct {
	Notification
	RequestVariables *string `json:"request_variables"`
	ResponseBody     *string `json:"response_body"`
	ResponseHeaders  *string `json:"response_headers"`
}

// NotificationList is the paginated /Notifications (account) and
// /Calls/{sid}/Notifications response.
type NotificationList struct {
	Page
	Notifications []Notification `json:"notifications"`
}

// NotificationsList is the former name of NotificationList.
//
// Deprecated: use NotificationList.
type NotificationsList = NotificationList

// CallEventRequest is the request half of a CallEvent.
type CallEventRequest struct {
	Method     string            `json:"method"`
	Parameters map[string]string `json:"parameters"`
	URL        string            `json:"url"`
}

// CallEventResponse is the response half of a CallEvent.
type CallEventResponse struct {
	ContentType     string `json:"content_type"`
	DateCreated     string `json:"date_created"`
	RequestDuration int    `json:"request_duration"`
	ResponseBody    string `json:"response_body"`
	ResponseCode    int    `json:"response_code"`
}

// CallEvent is one REST request/response recorded against a call (the
// create and each update).
type CallEvent struct {
	Request  *CallEventRequest  `json:"request"`
	Response *CallEventResponse `json:"response"`
}

// CallEventList is the paginated /Calls/{sid}/Events response.
type CallEventList struct {
	Page
	Events []CallEvent `json:"events"`
}

// EventsList is the former name of CallEventList.
//
// Deprecated: use CallEventList.
type EventsList = CallEventList

// ListNotifications returns a page of notifications recorded for this call.
// GET /Calls/{sid}/Notifications.
func (s *CallsService) ListNotifications(ctx context.Context, callSid string, params ListNotificationsParams) (*NotificationList, error) {
	var out NotificationList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid, "Notifications"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// IterateNotifications walks every notification for this call lazily.
func (s *CallsService) IterateNotifications(ctx context.Context, callSid string, params ListNotificationsParams) *Pager[Notification] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Calls", callSid, "Notifications"), query: params.query()},
		func(l *NotificationList) ([]Notification, PageLinks) { return l.Notifications, l.Page })
}

// GetNotification fetches one notification recorded for this call.
// GET /Calls/{sid}/Notifications/{sid}.
func (s *CallsService) GetNotification(ctx context.Context, callSid, notificationSid string) (*NotificationFetch, error) {
	var out NotificationFetch
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid, "Notifications", notificationSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListEvents returns a page of the REST request/response events recorded
// for this call. GET /Calls/{sid}/Events.
func (s *CallsService) ListEvents(ctx context.Context, callSid string, params ListPageParams) (*CallEventList, error) {
	var out CallEventList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Calls", callSid, "Events"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// IterateEvents walks every event recorded for this call lazily.
func (s *CallsService) IterateEvents(ctx context.Context, callSid string, params ListPageParams) *Pager[CallEvent] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Calls", callSid, "Events"), query: params.query()},
		func(l *CallEventList) ([]CallEvent, PageLinks) { return l.Events, l.Page })
}

// UserDefinedMessage is the receipt returned when a user-defined message is
// delivered to a Voice SDK client on an active call.
type UserDefinedMessage struct {
	Sid         string `json:"sid"`
	AccountSid  string `json:"account_sid"`
	CallSid     string `json:"call_sid"`
	DateCreated string `json:"date_created"`
}

// SendUserDefinedMessageParams is the body for POST
// /Calls/{CallSid}/UserDefinedMessages. Content is the required stringified
// JSON object; IdempotencyKey is an optional per-request deduplication token.
type SendUserDefinedMessageParams struct {
	Content        string  `form:"Content"`
	IdempotencyKey *string `form:"IdempotencyKey"`
}

func (p SendUserDefinedMessageParams) form() url.Values {
	v := url.Values{}
	v.Set("Content", p.Content)
	setStringP(v, "IdempotencyKey", p.IdempotencyKey)
	return v
}

// SendUserDefinedMessage delivers a user-defined message to a Voice SDK
// client on the call. Non-SDK legs reject the request.
func (s *CallsService) SendUserDefinedMessage(ctx context.Context, callSid string, params SendUserDefinedMessageParams) (*UserDefinedMessage, error) {
	var out UserDefinedMessage
	if err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "UserDefinedMessages"),
		form:   params.form(),
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UserDefinedMessageSubscription describes a webhook subscribed to
// user-defined messages sent by a Voice SDK client during a call.
type UserDefinedMessageSubscription struct {
	Sid         *string `json:"sid"`
	AccountSid  *string `json:"account_sid"`
	CallSid     *string `json:"call_sid"`
	DateCreated *string `json:"date_created"`
	URI         *string `json:"uri"`
}

// CreateUserDefinedMessageSubscriptionParams is the subscription request body.
// Callback is required; Method defaults to POST server-side.
type CreateUserDefinedMessageSubscriptionParams struct {
	Callback       string  `form:"Callback"`
	Method         *string `form:"Method"`
	IdempotencyKey *string `form:"IdempotencyKey"`
}

func (p CreateUserDefinedMessageSubscriptionParams) form() url.Values {
	v := url.Values{}
	v.Set("Callback", p.Callback)
	setStringP(v, "Method", p.Method)
	setStringP(v, "IdempotencyKey", p.IdempotencyKey)
	return v
}

// CreateUserDefinedMessageSubscription subscribes a webhook to user-defined
// messages from a Voice SDK client on the call.
func (s *CallsService) CreateUserDefinedMessageSubscription(ctx context.Context, callSid string, params CreateUserDefinedMessageSubscriptionParams) (*UserDefinedMessageSubscription, error) {
	var out UserDefinedMessageSubscription
	if err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Calls", callSid, "UserDefinedMessageSubscriptions"),
		form:   params.form(),
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteUserDefinedMessageSubscription removes a subscription from the call.
func (s *CallsService) DeleteUserDefinedMessageSubscription(ctx context.Context, callSid, subscriptionSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Calls", callSid, "UserDefinedMessageSubscriptions", subscriptionSid),
	}, nil)
}

// Iterate walks every call matching the filters lazily, following each
// page's next_page_uri. See Pager.
func (s *CallsService) Iterate(ctx context.Context, params ListCallsParams) *Pager[Call] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Calls"), query: params.query()},
		func(l *CallList) ([]Call, PageLinks) { return l.Calls, l.Page })
}

// IterateRecordings walks every recording made on this call lazily.
func (s *CallsService) IterateRecordings(ctx context.Context, callSid string, params ListCallRecordingsParams) *Pager[Recording] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Calls", callSid, "Recordings"), query: params.query()},
		func(l *RecordingList) ([]Recording, PageLinks) { return l.Recordings, l.Page })
}

// --- helpers shared across param structs ---

func setString(v url.Values, key, value string) {
	if value != "" {
		v.Set(key, value)
	}
}

func setStringP(v url.Values, key string, value *string) {
	if value != nil {
		v.Set(key, *value)
	}
}

func setIntP(v url.Values, key string, value *int) {
	if value != nil {
		v.Set(key, strconv.Itoa(*value))
	}
}

func setBoolP(v url.Values, key string, value *bool) {
	if value == nil {
		return
	}
	if *value {
		v.Set(key, "true")
	} else {
		v.Set(key, "false")
	}
}
