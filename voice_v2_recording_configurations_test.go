package voiceml_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

const rcTestID = "voice_recordingconfiguration_01manqhpqnfa38k84en03gqd4b"

func strp(s string) *string { return &s }
func intp(i int) *int       { return &i }

func rcTestPayload() map[string]any {
	return map[string]any{
		"account_sid": testAccountSid,
		"configuration": map[string]any{
			"callRecordingStatusCallback": map[string]any{
				"events": []string{"in-progress", "completed"}, "method": "POST", "url": "https://example.com/cb",
			},
			"compositionPolicy": map[string]any{"channels": "mono", "track": "inbound", "trim": "do-not-trim"},
			"conferenceRecordingStatusCallback": map[string]any{
				"events": []string{"completed"}, "method": "POST", "url": "https://example.com/conf",
			},
			"configurationType": "Recording",
			"features":          []map[string]any{{"type": "transcriptionConfiguration", "featureId": "f1"}},
			"mediaTransformations": []map[string]any{
				{"type": "redactionConfiguration", "mediaTransformationId": "m1"},
			},
		},
		"date_created": "2026-12-25T04:32:00Z",
		"date_updated": "2026-12-25T04:32:00Z",
		"description":  "test config",
		"id":           rcTestID,
		"unique_name":  "my_rec_cfg",
	}
}

func rcTestParams() voiceml.CreateVoiceV2RecordingConfigurationParams {
	ch := "mono"
	ev := []string{"completed"}
	m := "POST"
	u := "https://example.com/cb"
	return voiceml.CreateVoiceV2RecordingConfigurationParams{
		Configuration: &voiceml.VoiceV2RecordingConfigurationObject{
			ConfigurationType: "Recording",
			CompositionPolicy: &voiceml.VoiceV2RecordingCompositionPolicy{Channels: &ch},
			CallRecordingStatusCallback: &voiceml.VoiceV2RecordingStatusCallback{
				Events: &ev, Method: &m, URL: &u,
			},
			Features:             []voiceml.VoiceV2RecordingFeature{{Type: strp("transcriptionConfiguration"), FeatureID: strp("f1")}},
			MediaTransformations: []voiceml.VoiceV2RecordingMediaTransformation{{Type: strp("redactionConfiguration"), MediaTransformationID: strp("m1")}},
		},
		Description: strp("test config"),
		UniqueName:  strp("my_rec_cfg"),
	}
}

func TestVoiceV2RecordingConfigurationsCreate(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{jsonStep(201, rcTestPayload())}, nil)
	defer done()

	out, err := c.VoiceV2RecordingConfigurations.Create(context.Background(), rcTestParams())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if voiceml.StringValue(out.ID) != rcTestID || out.Configuration == nil || out.Configuration.CompositionPolicy == nil ||
		voiceml.StringValue(out.Configuration.CompositionPolicy.Channels) != "mono" ||
		len(out.Configuration.Features) != 1 || voiceml.StringValue(out.Configuration.Features[0].FeatureID) != "f1" ||
		len(out.Configuration.MediaTransformations) != 1 || voiceml.StringValue(out.Configuration.MediaTransformations[0].MediaTransformationID) != "m1" {
		t.Errorf("decoded Create response wrong: %+v", out)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(rec.requests))
	}
	r := rec.requests[0]
	if r.Method != "POST" || r.Path != "/v2/Configurations/Recording" || r.Query != "" {
		t.Errorf("Create request = %s %s?%s", r.Method, r.Path, r.Query)
	}
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(r.Body, &body); err != nil {
		t.Fatalf("request body JSON: %v", err)
	}
	if body["unique_name"] != "my_rec_cfg" || body["description"] != "test config" || body["configuration"] == nil {
		t.Errorf("request body keys wrong: %v", body)
	}
}

func TestVoiceV2RecordingConfigurationsFetchByIDAndUniqueName(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, rcTestPayload()), jsonStep(200, rcTestPayload())}, nil)
	defer done()

	for _, key := range []string{rcTestID, "my_rec_cfg"} {
		out, err := c.VoiceV2RecordingConfigurations.Fetch(context.Background(), key)
		if err != nil || voiceml.StringValue(out.ID) != rcTestID {
			t.Fatalf("Fetch(%q): out=%v err=%v", key, out, err)
		}
	}
	if len(rec.requests) != 2 || rec.requests[0].Path != "/v2/Configurations/Recording/"+rcTestID || rec.requests[1].Path != "/v2/Configurations/Recording/my_rec_cfg" {
		t.Errorf("Fetch paths = %+v", rec.requests)
	}
}

func TestVoiceV2RecordingConfigurationsList(t *testing.T) {
	listBody := map[string]any{
		"content": []map[string]any{rcTestPayload()},
		"meta": map[string]any{
			"direct_token": true, "list_key": "content", "next_token": "tok2", "page_size": 1, "previous_token": "",
		},
	}
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, listBody), jsonStep(200, listBody), jsonStep(200, listBody)}, nil)
	defer done()

	p1, err := c.VoiceV2RecordingConfigurations.List(context.Background(), nil)
	if err != nil || len(p1.Content) != 1 || p1.Meta == nil || voiceml.StringValue(p1.Meta.NextToken) != "tok2" || p1.Meta.PageSize == nil || *p1.Meta.PageSize != 1 {
		t.Fatalf("List(nil) = %+v err=%v", p1, err)
	}
	if rec.requests[0].Query != "" {
		t.Errorf("List(nil) query = %q, want empty", rec.requests[0].Query)
	}

	p2, err := c.VoiceV2RecordingConfigurations.List(context.Background(), &voiceml.ListVoiceV2RecordingConfigurationsParams{PageSize: intp(5), PageToken: strp("tok 1")})
	if err != nil || len(p2.Content) != 1 {
		t.Fatalf("List(params) err=%v", err)
	}
	q, _ := url.ParseQuery(rec.requests[1].Query)
	if q.Get("pageSize") != "5" || q.Get("pageToken") != "tok 1" || len(q) != 2 {
		t.Errorf("List query = %q", rec.requests[1].Query)
	}

	_, err = c.VoiceV2RecordingConfigurations.List(context.Background(), &voiceml.ListVoiceV2RecordingConfigurationsParams{PageSize: intp(2)})
	if err != nil {
		t.Fatal(err)
	}
	q2, _ := url.ParseQuery(rec.requests[2].Query)
	if q2.Get("pageSize") != "2" || q2.Get("pageToken") != "" || len(q2) != 1 {
		t.Errorf("partial List query = %q", rec.requests[2].Query)
	}
}

func TestVoiceV2RecordingConfigurationsUpdateAndDelete(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{
		jsonStep(200, rcTestPayload()),
		plainStep(204, "", nil),
	}, nil)
	defer done()

	up, err := c.VoiceV2RecordingConfigurations.Update(context.Background(), rcTestID, rcTestParams())
	if err != nil || voiceml.StringValue(up.UniqueName) != "my_rec_cfg" {
		t.Fatalf("Update = %+v err=%v", up, err)
	}
	if err := c.VoiceV2RecordingConfigurations.Delete(context.Background(), rcTestID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if len(rec.requests) != 2 ||
		rec.requests[0].Method != "PUT" || rec.requests[0].Path != "/v2/Configurations/Recording/"+rcTestID ||
		rec.requests[1].Method != "DELETE" || rec.requests[1].Path != "/v2/Configurations/Recording/"+rcTestID || len(rec.requests[1].Body) != 0 {
		t.Errorf("Update/Delete requests = %+v", rec.requests)
	}
}

func TestVoiceV2RecordingConfigurationsErrorsAndValidation(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{
		jsonStep(404, map[string]any{"code": 46004, "message": "Recording: Configuration not found in account", "status": 404}),
		jsonStep(400, map[string]any{"code": 46007, "message": "Recording: Unique name can only be used to retrieve a configuration. Update operations must use the configuration ID", "status": 400}),
	}, nil)
	defer done()

	_, err := c.VoiceV2RecordingConfigurations.Fetch(context.Background(), "voice_recordingconfiguration_missing000000")
	var apiErr *voiceml.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 46004 || apiErr.StatusCode != 404 {
		t.Errorf("Fetch 404 err = %v (want *APIError code 46004 status 404)", err)
	}

	_, err = c.VoiceV2RecordingConfigurations.Update(context.Background(), "my_rec_cfg", rcTestParams())
	if !errors.As(err, &apiErr) || apiErr.Code != 46007 {
		t.Errorf("Update unique_name err = %v (want code 46007)", err)
	}

	// Invalid path segments are rejected client-side without a request.
	for _, bad := range []string{"", ".", ".."} {
		if _, err := c.VoiceV2RecordingConfigurations.Fetch(context.Background(), bad); err == nil {
			t.Errorf("Fetch(%q) expected validation error", bad)
		}
		if err := c.VoiceV2RecordingConfigurations.Delete(context.Background(), bad); err == nil {
			t.Errorf("Delete(%q) expected validation error", bad)
		}
	}
	if len(rec.requests) != 2 {
		t.Errorf("invalid ids sent HTTP requests: total %d, want 2", len(rec.requests))
	}
}
