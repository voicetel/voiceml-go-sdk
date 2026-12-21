package voiceml

import (
	"context"
	"net/url"
)

// ConferencesService is the /Conferences resource group plus participants
// and conference-scoped recordings.
type ConferencesService struct{ c *Client }

// Conference is a Twilio-compatible Conference resource.
type Conference struct {
	Sid                     *string           `json:"sid"`
	AccountSid              *string           `json:"account_sid"`
	FriendlyName            *string           `json:"friendly_name"`
	Status                  ConferenceStatus  `json:"status"`
	Region                  *string           `json:"region,omitempty"`
	APIVersion              *string           `json:"api_version"`
	URI                     *string           `json:"uri"`
	DateCreated             *string           `json:"date_created,omitempty"`
	DateUpdated             *string           `json:"date_updated,omitempty"`
	ReasonConferenceEnded   *string           `json:"reason_conference_ended,omitempty"`
	CallSidEndingConference *string           `json:"call_sid_ending_conference,omitempty"`
	SubresourceURIs         map[string]string `json:"subresource_uris,omitempty"`
	MemberCount             *int              `json:"member_count,omitempty"`
}

// ConferenceList is the paginated /Conferences list response.
type ConferenceList struct {
	Page
	Conferences []Conference `json:"conferences"`
}

// Participant is a single leg in a conference.
type Participant struct {
	CallSid                *string           `json:"call_sid"`
	ConferenceSid          *string           `json:"conference_sid"`
	AccountSid             *string           `json:"account_sid"`
	Muted                  *bool             `json:"muted"`
	Hold                   *bool             `json:"hold"`
	Coaching               *bool             `json:"coaching"`
	CallSidToCoach         *string           `json:"call_sid_to_coach,omitempty"`
	QueueTime              *string           `json:"queue_time"`
	StartConferenceOnEnter *bool             `json:"start_conference_on_enter"`
	EndConferenceOnExit    *bool             `json:"end_conference_on_exit"`
	Status                 ParticipantStatus `json:"status"`
	Label                  *string           `json:"label,omitempty"`
	URI                    *string           `json:"uri"`
	DateCreated            *string           `json:"date_created,omitempty"`
	DateUpdated            *string           `json:"date_updated,omitempty"`
}

// ParticipantList is the paginated /Conferences/{sid}/Participants list response.
type ParticipantList struct {
	Page
	Participants []Participant `json:"participants"`
}

// EndConferenceParams is the body End sends to POST /Conferences/{sid};
// Status is "completed". Use Update for announcements.
type EndConferenceParams struct {
	Status string `form:"Status"`
}

func (p EndConferenceParams) form() url.Values {
	v := url.Values{}
	v.Set("Status", p.Status)
	return v
}

// UpdateParticipantParams is the body for POST
// /Conferences/{sid}/Participants/{call_sid}. At least one of Muted / Hold
// must be set.
//
// AnnounceURL is played (audio) or run (TwiML with Play, Say, Pause or
// Redirect) to the participant; the server refuses it before the conference
// starts and while the participant is on hold. HoldURL is played or run
// while the participant is on hold. AnnounceMethod defaults to POST and
// HoldMethod to GET.
type UpdateParticipantParams struct {
	Muted               *bool   `form:"Muted"`
	Hold                *bool   `form:"Hold"`
	Coaching            *bool   `form:"Coaching"`
	CallSidToCoach      *string `form:"CallSidToCoach"`
	AnnounceURL         *string `form:"AnnounceUrl"`
	AnnounceMethod      *string `form:"AnnounceMethod"`
	HoldURL             *string `form:"HoldUrl"`
	HoldMethod          *string `form:"HoldMethod"`
	BeepOnExit          *bool   `form:"BeepOnExit"`
	EndConferenceOnExit *bool   `form:"EndConferenceOnExit"`
}

func (p UpdateParticipantParams) form() url.Values {
	v := url.Values{}
	setBoolP(v, "Muted", p.Muted)
	setBoolP(v, "Hold", p.Hold)
	setBoolP(v, "Coaching", p.Coaching)
	setStringP(v, "CallSidToCoach", p.CallSidToCoach)
	setStringP(v, "AnnounceUrl", p.AnnounceURL)
	setStringP(v, "AnnounceMethod", p.AnnounceMethod)
	setStringP(v, "HoldUrl", p.HoldURL)
	setStringP(v, "HoldMethod", p.HoldMethod)
	setBoolP(v, "BeepOnExit", p.BeepOnExit)
	setBoolP(v, "EndConferenceOnExit", p.EndConferenceOnExit)
	return v
}

// UpdateConferenceParams is the body for POST /Conferences/{sid}. Every
// field is optional: Status "completed" ends the conference; AnnounceURL is
// played (audio) or run (TwiML with Play, Say, Pause or Redirect) to the
// whole conference, fetched with AnnounceMethod (default POST).
type UpdateConferenceParams struct {
	Status         *string `form:"Status"`
	AnnounceURL    *string `form:"AnnounceUrl"`
	AnnounceMethod *string `form:"AnnounceMethod"`
}

func (p UpdateConferenceParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "Status", p.Status)
	setStringP(v, "AnnounceUrl", p.AnnounceURL)
	setStringP(v, "AnnounceMethod", p.AnnounceMethod)
	return v
}

// ListConferencesParams are the filter / pagination query params for GET /Conferences.
type ListConferencesParams struct {
	FriendlyName  string
	Status        string
	DateCreated   string
	DateCreatedLt string
	DateCreatedGt string
	DateUpdated   string
	DateUpdatedLt string
	DateUpdatedGt string
	Page          *int
	PageSize      *int
	PageToken     string
}

func (p ListConferencesParams) query() url.Values {
	v := url.Values{}
	setString(v, "FriendlyName", p.FriendlyName)
	setString(v, "Status", p.Status)
	setString(v, "DateCreated", p.DateCreated)
	setString(v, "DateCreated<", p.DateCreatedLt)
	setString(v, "DateCreated>", p.DateCreatedGt)
	setString(v, "DateUpdated", p.DateUpdated)
	setString(v, "DateUpdated<", p.DateUpdatedLt)
	setString(v, "DateUpdated>", p.DateUpdatedGt)
	setIntP(v, "Page", p.Page)
	setIntP(v, "PageSize", p.PageSize)
	setString(v, "PageToken", p.PageToken)
	return v
}

// CreateParticipantParams is the body for POST
// /Conferences/{sid}/Participants. From and To are required.
// ConferenceStatusCallback receives the participant's conference lifecycle
// events (ConferenceStatusCallbackEvent filters them — space- or
// comma-separated; ConferenceStatusCallbackMethod is "GET" or "POST").
type CreateParticipantParams struct {
	From                           string  `form:"From"`
	To                             string  `form:"To"`
	Label                          *string `form:"Label"`
	Muted                          *bool   `form:"Muted"`
	StartConferenceOnEnter         *bool   `form:"StartConferenceOnEnter"`
	EndConferenceOnExit            *bool   `form:"EndConferenceOnExit"`
	Timeout                        *int    `form:"Timeout"`
	TimeLimit                      *int    `form:"TimeLimit"`
	Coaching                       *bool   `form:"Coaching"`
	CallSidToCoach                 *string `form:"CallSidToCoach"`
	ClientNotificationURL          *string `form:"ClientNotificationUrl"`
	StatusCallback                 *string `form:"StatusCallback"`
	StatusCallbackMethod           *string `form:"StatusCallbackMethod"`
	StatusCallbackEvent            *string `form:"StatusCallbackEvent"`
	Byoc                           *string `form:"Byoc"`
	ConferenceStatusCallback       *string `form:"ConferenceStatusCallback"`
	ConferenceStatusCallbackMethod *string `form:"ConferenceStatusCallbackMethod"`
	ConferenceStatusCallbackEvent  *string `form:"ConferenceStatusCallbackEvent"`

	// Conference settings, applied when this participant creates the
	// conference. Beep is "true", "false", "onEnter" or "onExit";
	// ConferenceRecord is "true", "false", "record-from-start" or
	// "do-not-record"; ConferenceTrim is "trim-silence" or "do-not-trim";
	// MaxParticipants is 2-250. WaitURL is played (audio) or run (TwiML)
	// while the conference waits to start; an empty value plays nothing.
	// ConferenceRecordingStatusCallbackEvent values are sent as repeated
	// keys (in-progress, completed, failed, absent).
	Beep                                    *string  `form:"Beep"`
	WaitURL                                 *string  `form:"WaitUrl"`
	WaitMethod                              *string  `form:"WaitMethod"`
	MaxParticipants                         *int     `form:"MaxParticipants"`
	ConferenceRecord                        *string  `form:"ConferenceRecord"`
	ConferenceTrim                          *string  `form:"ConferenceTrim"`
	ConferenceRecordingStatusCallback       *string  `form:"ConferenceRecordingStatusCallback"`
	ConferenceRecordingStatusCallbackMethod *string  `form:"ConferenceRecordingStatusCallbackMethod"`
	ConferenceRecordingStatusCallbackEvent  []string `form:"ConferenceRecordingStatusCallbackEvent"`

	// Participant call recording. RecordingChannels is "mono" or "dual";
	// RecordingTrack is "inbound", "outbound" or "both"; Trim is
	// "trim-silence" or "do-not-trim".
	Record                        *bool   `form:"Record"`
	RecordingChannels             *string `form:"RecordingChannels"`
	RecordingTrack                *string `form:"RecordingTrack"`
	RecordingStatusCallback       *string `form:"RecordingStatusCallback"`
	RecordingStatusCallbackMethod *string `form:"RecordingStatusCallbackMethod"`
	Trim                          *string `form:"Trim"`

	// Answering-machine detection on the participant's call (always
	// asynchronous). MachineDetection is "Enable" or "DetectMessageEnd";
	// the verdict is requested at AmdStatusCallback.
	MachineDetection                   *string `form:"MachineDetection"`
	MachineDetectionTimeout            *int    `form:"MachineDetectionTimeout"`
	MachineDetectionSpeechThreshold    *int    `form:"MachineDetectionSpeechThreshold"`
	MachineDetectionSpeechEndThreshold *int    `form:"MachineDetectionSpeechEndThreshold"`
	MachineDetectionSilenceTimeout     *int    `form:"MachineDetectionSilenceTimeout"`
	AmdStatusCallback                  *string `form:"AmdStatusCallback"`
	AmdStatusCallbackMethod            *string `form:"AmdStatusCallbackMethod"`
}

func (p CreateParticipantParams) form() url.Values {
	v := url.Values{}
	v.Set("From", p.From)
	v.Set("To", p.To)
	setStringP(v, "Label", p.Label)
	setBoolP(v, "Muted", p.Muted)
	setBoolP(v, "StartConferenceOnEnter", p.StartConferenceOnEnter)
	setBoolP(v, "EndConferenceOnExit", p.EndConferenceOnExit)
	setIntP(v, "Timeout", p.Timeout)
	setIntP(v, "TimeLimit", p.TimeLimit)
	setBoolP(v, "Coaching", p.Coaching)
	setStringP(v, "CallSidToCoach", p.CallSidToCoach)
	setStringP(v, "ClientNotificationUrl", p.ClientNotificationURL)
	setStringP(v, "StatusCallback", p.StatusCallback)
	setStringP(v, "StatusCallbackMethod", p.StatusCallbackMethod)
	setStringP(v, "StatusCallbackEvent", p.StatusCallbackEvent)
	setStringP(v, "Byoc", p.Byoc)
	setStringP(v, "ConferenceStatusCallback", p.ConferenceStatusCallback)
	setStringP(v, "ConferenceStatusCallbackMethod", p.ConferenceStatusCallbackMethod)
	setStringP(v, "ConferenceStatusCallbackEvent", p.ConferenceStatusCallbackEvent)
	setStringP(v, "Beep", p.Beep)
	setStringP(v, "WaitUrl", p.WaitURL)
	setStringP(v, "WaitMethod", p.WaitMethod)
	setIntP(v, "MaxParticipants", p.MaxParticipants)
	setStringP(v, "ConferenceRecord", p.ConferenceRecord)
	setStringP(v, "ConferenceTrim", p.ConferenceTrim)
	setStringP(v, "ConferenceRecordingStatusCallback", p.ConferenceRecordingStatusCallback)
	setStringP(v, "ConferenceRecordingStatusCallbackMethod", p.ConferenceRecordingStatusCallbackMethod)
	for _, e := range p.ConferenceRecordingStatusCallbackEvent {
		v.Add("ConferenceRecordingStatusCallbackEvent", e)
	}
	setBoolP(v, "Record", p.Record)
	setStringP(v, "RecordingChannels", p.RecordingChannels)
	setStringP(v, "RecordingTrack", p.RecordingTrack)
	setStringP(v, "RecordingStatusCallback", p.RecordingStatusCallback)
	setStringP(v, "RecordingStatusCallbackMethod", p.RecordingStatusCallbackMethod)
	setStringP(v, "Trim", p.Trim)
	setStringP(v, "MachineDetection", p.MachineDetection)
	setIntP(v, "MachineDetectionTimeout", p.MachineDetectionTimeout)
	setIntP(v, "MachineDetectionSpeechThreshold", p.MachineDetectionSpeechThreshold)
	setIntP(v, "MachineDetectionSpeechEndThreshold", p.MachineDetectionSpeechEndThreshold)
	setIntP(v, "MachineDetectionSilenceTimeout", p.MachineDetectionSilenceTimeout)
	setStringP(v, "AmdStatusCallback", p.AmdStatusCallback)
	setStringP(v, "AmdStatusCallbackMethod", p.AmdStatusCallbackMethod)
	return v
}

// ListParticipantsParams are the filter / pagination query params for
// GET /Conferences/{sid}/Participants.
type ListParticipantsParams struct {
	Muted     *bool
	Hold      *bool
	Coaching  *bool
	Page      *int
	PageSize  *int
	PageToken string
}

func (p ListParticipantsParams) query() url.Values {
	v := url.Values{}
	setBoolP(v, "Muted", p.Muted)
	setBoolP(v, "Hold", p.Hold)
	setBoolP(v, "Coaching", p.Coaching)
	setIntP(v, "Page", p.Page)
	setIntP(v, "PageSize", p.PageSize)
	setString(v, "PageToken", p.PageToken)
	return v
}

// List returns all conferences for this account. GET /Conferences.
func (s *ConferencesService) List(ctx context.Context, params ListConferencesParams) (*ConferenceList, error) {
	var out ConferenceList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Iterate walks every conference matching the filters lazily, following
// each page's next_page_uri. See Pager.
func (s *ConferencesService) Iterate(ctx context.Context, params ListConferencesParams) *Pager[Conference] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Conferences"), query: params.query()},
		func(l *ConferenceList) ([]Conference, PageLinks) { return l.Conferences, l.Page })
}

// Get fetches a conference by SID. GET /Conferences/{sid}.
func (s *ConferencesService) Get(ctx context.Context, conferenceSid string) (*Conference, error) {
	var out Conference
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences", conferenceSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// End terminates a conference. POST /Conferences/{sid}. Pass nil to default
// to Status="completed".
func (s *ConferencesService) End(ctx context.Context, conferenceSid string, params *EndConferenceParams) (*Conference, error) {
	body := EndConferenceParams{Status: "completed"}
	if params != nil {
		body = *params
	}
	var out Conference
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid),
		form:   body.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a conference: end it (Status "completed") or play an
// announcement to every participant. POST /Conferences/{sid}.
func (s *ConferencesService) Update(ctx context.Context, conferenceSid string, params UpdateConferenceParams) (*Conference, error) {
	var out Conference
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateParticipant dials a leg into a conference.
// POST /Conferences/{sid}/Participants.
func (s *ConferencesService) CreateParticipant(ctx context.Context, conferenceSid string, params CreateParticipantParams) (*Participant, error) {
	var out Participant
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid, "Participants"),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListParticipants returns the legs currently in a conference.
// GET /Conferences/{sid}/Participants.
func (s *ConferencesService) ListParticipants(ctx context.Context, conferenceSid string, params ListParticipantsParams) (*ParticipantList, error) {
	var out ParticipantList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences", conferenceSid, "Participants"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// IterateParticipants walks every participant in a conference lazily.
func (s *ConferencesService) IterateParticipants(ctx context.Context, conferenceSid string, params ListParticipantsParams) *Pager[Participant] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Conferences", conferenceSid, "Participants"), query: params.query()},
		func(l *ParticipantList) ([]Participant, PageLinks) { return l.Participants, l.Page })
}

// GetParticipant fetches a single participant by its call SID.
// GET /Conferences/{sid}/Participants/{call_sid}.
func (s *ConferencesService) GetParticipant(ctx context.Context, conferenceSid, callSid string) (*Participant, error) {
	var out Participant
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences", conferenceSid, "Participants", callSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateParticipant mutes/unmutes or holds/unholds a participant.
// POST /Conferences/{sid}/Participants/{call_sid}.
func (s *ConferencesService) UpdateParticipant(ctx context.Context, conferenceSid, callSid string, params UpdateParticipantParams) (*Participant, error) {
	var out Participant
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid, "Participants", callSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// KickParticipant ejects a participant from a conference.
// DELETE /Conferences/{sid}/Participants/{call_sid}.
func (s *ConferencesService) KickParticipant(ctx context.Context, conferenceSid, callSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Conferences", conferenceSid, "Participants", callSid),
	}, nil)
}

// ListRecordings returns recordings made of this conference.
// GET /Conferences/{sid}/Recordings.
func (s *ConferencesService) ListRecordings(ctx context.Context, conferenceSid string, params ListCallRecordingsParams) (*RecordingList, error) {
	var out RecordingList
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences", conferenceSid, "Recordings"),
		query:  params.query(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// IterateRecordings walks every recording of a conference lazily.
func (s *ConferencesService) IterateRecordings(ctx context.Context, conferenceSid string, params ListCallRecordingsParams) *Pager[Recording] {
	return newPager(ctx, s.c, s.c.t, requestOpts{method: "GET", path: s.c.pathf("Conferences", conferenceSid, "Recordings"), query: params.query()},
		func(l *RecordingList) ([]Recording, PageLinks) { return l.Recordings, l.Page })
}

// StartConferenceRecordingParams is the body for
// POST /Conferences/{sid}/Recordings.
type StartConferenceRecordingParams struct {
	RecordingStatusCallback       *string `form:"RecordingStatusCallback"`
	RecordingStatusCallbackMethod *string `form:"RecordingStatusCallbackMethod"`
	RecordingStatusCallbackEvent  *string `form:"RecordingStatusCallbackEvent"`
}

func (p StartConferenceRecordingParams) form() url.Values {
	v := url.Values{}
	setStringP(v, "RecordingStatusCallback", p.RecordingStatusCallback)
	setStringP(v, "RecordingStatusCallbackMethod", p.RecordingStatusCallbackMethod)
	setStringP(v, "RecordingStatusCallbackEvent", p.RecordingStatusCallbackEvent)
	return v
}

// StartRecording begins recording a live conference.
// POST /Conferences/{sid}/Recordings. Pass nil for default options.
func (s *ConferencesService) StartRecording(ctx context.Context, conferenceSid string, params *StartConferenceRecordingParams) (*Recording, error) {
	var form url.Values
	if params != nil {
		form = params.form()
	}
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid, "Recordings"),
		form:   form,
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRecording fetches metadata for a recording on this conference.
// GET /Conferences/{sid}/Recordings/{rsid}.
func (s *ConferencesService) GetRecording(ctx context.Context, conferenceSid, recordingSid string) (*Recording, error) {
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "GET",
		path:   s.c.pathf("Conferences", conferenceSid, "Recordings", recordingSid),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRecording changes the state of a conference-scoped recording.
// POST /Conferences/{sid}/Recordings/{rsid}.
func (s *ConferencesService) UpdateRecording(ctx context.Context, conferenceSid, recordingSid string, params UpdateRecordingParams) (*Recording, error) {
	var out Recording
	err := s.c.t.do(ctx, requestOpts{
		method: "POST",
		path:   s.c.pathf("Conferences", conferenceSid, "Recordings", recordingSid),
		form:   params.form(),
	}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRecording removes a conference-scoped recording.
// DELETE /Conferences/{sid}/Recordings/{rsid}.
func (s *ConferencesService) DeleteRecording(ctx context.Context, conferenceSid, recordingSid string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE",
		path:   s.c.pathf("Conferences", conferenceSid, "Recordings", recordingSid),
	}, nil)
}
