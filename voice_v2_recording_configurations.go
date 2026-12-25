package voiceml

import (
	"context"
	"net/url"
	"strconv"
)

// Voice /v2 Recording Configurations (/v2/Configurations/Recording, #821):
// reusable recording settings a tenant stores by id (and optional unique_name)
// and applies to <Record>, <Dial>, <Conference> and recording APIs by passing
// the configuration id (or unique_name on verbs/GET) as recordingConfigurationId.
// The routes live on the default VoiceML host under /v2, JSON bodies, no .json
// suffix, and Basic auth.

// VoiceV2RecordingStatusCallback is a callback block inside a Recording
// Configuration (callRecordingStatusCallback or conferenceRecordingStatusCallback).
// Pointer fields stay nil when the configuration leaves them unset (the API
// echoes them as JSON null).
type VoiceV2RecordingStatusCallback struct {
	Events *[]string `json:"events,omitempty"`
	Method *string   `json:"method,omitempty"`
	URL    *string   `json:"url,omitempty"`
}

// VoiceV2RecordingCompositionPolicy holds channels, track and trim inside a
// Recording Configuration; each pointer is nil when unset.
type VoiceV2RecordingCompositionPolicy struct {
	Channels *string `json:"channels,omitempty"`
	Track    *string `json:"track,omitempty"`
	Trim     *string `json:"trim,omitempty"`
}

// VoiceV2RecordingFeature is one features[] entry of a Recording Configuration
// (type "transcriptionConfiguration").
type VoiceV2RecordingFeature struct {
	Description *string `json:"description,omitempty"`
	FeatureID   *string `json:"featureId,omitempty"`
	Type        *string `json:"type,omitempty"`
}

// VoiceV2RecordingMediaTransformation is one mediaTransformations[] entry of
// a Recording Configuration (type "redactionConfiguration").
type VoiceV2RecordingMediaTransformation struct {
	Description           *string `json:"description,omitempty"`
	MediaTransformationID *string `json:"mediaTransformationId,omitempty"`
	Type                  *string `json:"type,omitempty"`
}

// VoiceV2RecordingConfigurationObject is the configuration object stored and
// echoed by /v2/Configurations/Recording. The server echoes every known key
// (null when unset); omitempty tags only affect request bodies where a nil
// field omits that key.
type VoiceV2RecordingConfigurationObject struct {
	CallRecordingStatusCallback       *VoiceV2RecordingStatusCallback       `json:"callRecordingStatusCallback,omitempty"`
	CompositionPolicy                 *VoiceV2RecordingCompositionPolicy    `json:"compositionPolicy,omitempty"`
	ConferenceRecordingStatusCallback *VoiceV2RecordingStatusCallback       `json:"conferenceRecordingStatusCallback,omitempty"`
	ConfigurationType                 string                                `json:"configurationType"`
	Features                          []VoiceV2RecordingFeature             `json:"features,omitempty"`
	MediaTransformations              []VoiceV2RecordingMediaTransformation `json:"mediaTransformations,omitempty"`
}

// VoiceV2RecordingConfiguration is the /v2/Configurations/Recording resource
// as echoed by the API. ID is "voice_recordingconfiguration_" + 26 lowercase
// base32 characters; UniqueName and Description are nil when unset.
type VoiceV2RecordingConfiguration struct {
	AccountSid    *string                              `json:"account_sid"`
	Configuration *VoiceV2RecordingConfigurationObject `json:"configuration"`
	DateCreated   *string                              `json:"date_created"`
	DateUpdated   *string                              `json:"date_updated"`
	Description   *string                              `json:"description"`
	ID            *string                              `json:"id"`
	UniqueName    *string                              `json:"unique_name"`
}

// VoiceV2RecordingConfigurationListMeta is the meta envelope of a Recording
// Configurations list page.
type VoiceV2RecordingConfigurationListMeta struct {
	DirectToken   *bool   `json:"direct_token"`
	ListKey       *string `json:"list_key"`
	NextToken     *string `json:"next_token"`
	PageSize      *int    `json:"page_size"`
	PreviousToken *string `json:"previous_token"`
}

// VoiceV2RecordingConfigurationList is one page of Recording Configurations
// ({content: [...], meta: {...}}, oldest first).
type VoiceV2RecordingConfigurationList struct {
	Content []VoiceV2RecordingConfiguration        `json:"content"`
	Meta    *VoiceV2RecordingConfigurationListMeta `json:"meta"`
}

// CreateVoiceV2RecordingConfigurationParams is the JSON body for POST
// /v2/Configurations/Recording and PUT /v2/Configurations/Recording/{IdOrUniqueName}.
// Configuration is required (ConfigurationType "Recording"); UniqueName and
// Description are optional.
type CreateVoiceV2RecordingConfigurationParams struct {
	Configuration *VoiceV2RecordingConfigurationObject `json:"configuration"`
	Description   *string                              `json:"description,omitempty"`
	UniqueName    *string                              `json:"unique_name,omitempty"`
}

// UpdateVoiceV2RecordingConfigurationParams is the full-replace body for PUT
// /v2/Configurations/Recording/{IdOrUniqueName}. It is identical to create;
// omitted UniqueName and Description become null on the resource.
type UpdateVoiceV2RecordingConfigurationParams = CreateVoiceV2RecordingConfigurationParams

// ListVoiceV2RecordingConfigurationsParams filters GET /v2/Configurations/Recording.
// PageSize is 1..1000 (nil uses server default); PageToken is a page token from
// a previous page's NextToken/PreviousToken (nil for the first page).
type ListVoiceV2RecordingConfigurationsParams struct {
	PageSize  *int
	PageToken *string
}

// VoiceV2RecordingConfigurationsService is the Voice /v2 Recording
// Configurations resource group on the default host.
type VoiceV2RecordingConfigurationsService struct{ c *Client }

// Create creates a Recording Configuration (POST /v2/Configurations/Recording -> 201).
func (s *VoiceV2RecordingConfigurationsService) Create(ctx context.Context, params CreateVoiceV2RecordingConfigurationParams) (*VoiceV2RecordingConfiguration, error) {
	var out VoiceV2RecordingConfiguration
	if err := s.c.t.do(ctx, requestOpts{
		method: "POST", path: apiRoute("/v2", "Configurations", "Recording"), json: params,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Fetch retrieves a Recording Configuration by id or unique_name
// (GET /v2/Configurations/Recording/{IdOrUniqueName} -> 200).
func (s *VoiceV2RecordingConfigurationsService) Fetch(ctx context.Context, idOrUniqueName string) (*VoiceV2RecordingConfiguration, error) {
	var out VoiceV2RecordingConfiguration
	if err := s.c.t.do(ctx, requestOpts{
		method: "GET", path: apiRoute("/v2", "Configurations", "Recording", idOrUniqueName),
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List pages Recording Configurations oldest first (GET /v2/Configurations/Recording -> 200).
// A nil params (or nil fields) omits the corresponding query parameter.
func (s *VoiceV2RecordingConfigurationsService) List(ctx context.Context, params *ListVoiceV2RecordingConfigurationsParams) (*VoiceV2RecordingConfigurationList, error) {
	q := url.Values{}
	if params != nil {
		if params.PageSize != nil {
			q.Set("pageSize", strconv.Itoa(*params.PageSize))
		}
		if params.PageToken != nil {
			q.Set("pageToken", *params.PageToken)
		}
	}
	var out VoiceV2RecordingConfigurationList
	if err := s.c.t.do(ctx, requestOpts{
		method: "GET", path: apiRoute("/v2", "Configurations", "Recording"), query: q,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update full-replaces a Recording Configuration by id
// (PUT /v2/Configurations/Recording/{IdOrUniqueName} -> 200). Like Twilio, updates
// require the configuration id (unique_name is refused with 46007).
func (s *VoiceV2RecordingConfigurationsService) Update(ctx context.Context, id string, params UpdateVoiceV2RecordingConfigurationParams) (*VoiceV2RecordingConfiguration, error) {
	var out VoiceV2RecordingConfiguration
	if err := s.c.t.do(ctx, requestOpts{
		method: "PUT", path: apiRoute("/v2", "Configurations", "Recording", id), json: params,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a Recording Configuration by id
// (DELETE /v2/Configurations/Recording/{IdOrUniqueName} -> 204). Deleting by
// unique_name is refused with 46007; an unknown id answers 46004.
func (s *VoiceV2RecordingConfigurationsService) Delete(ctx context.Context, id string) error {
	return s.c.t.do(ctx, requestOpts{
		method: "DELETE", path: apiRoute("/v2", "Configurations", "Recording", id),
	}, nil)
}
