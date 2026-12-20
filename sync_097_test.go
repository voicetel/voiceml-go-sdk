package voiceml_test

// Wire tests for the corrected 0.9.7 surface (callBroadcast 44f768a2):
// conference / participant fields, IncomingPhoneNumber routing, recording
// audio channels, account and Messaging Service extensions, /v1 and /v2
// cursor params, the Idempotency-Key header, and the new response fields.

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

// --- Request encoding for the corrected 0.9.7 surface. ---------------------

func ok200() []handlerStep { return []handlerStep{jsonStep(200, map[string]any{})} }

func TestCreateParticipantConferenceRecordingAndAMDFields(t *testing.T) {
	c, rec, done := newClient(t, ok200(), nil)
	defer done()
	_, err := c.Conferences.CreateParticipant(context.Background(), "CF1", voiceml.CreateParticipantParams{
		From: "+15005550006", To: "+15005550007",
		Beep: voiceml.String("onEnter"), WaitURL: voiceml.String(""), WaitMethod: voiceml.String("GET"),
		MaxParticipants: voiceml.Int(10), ConferenceRecord: voiceml.String("record-from-start"),
		ConferenceTrim:                          voiceml.String("do-not-trim"),
		ConferenceRecordingStatusCallback:       voiceml.String("https://e.test/cr"),
		ConferenceRecordingStatusCallbackMethod: voiceml.String("GET"),
		ConferenceRecordingStatusCallbackEvent:  []string{"in-progress", "completed"},
		Record:                                  voiceml.Bool(true), RecordingChannels: voiceml.String("dual"),
		RecordingTrack: voiceml.String("inbound"), RecordingStatusCallback: voiceml.String("https://e.test/r"),
		RecordingStatusCallbackMethod: voiceml.String("GET"), Trim: voiceml.String("trim-silence"),
		MachineDetection: voiceml.String("DetectMessageEnd"), MachineDetectionTimeout: voiceml.Int(30),
		MachineDetectionSpeechThreshold: voiceml.Int(2400), MachineDetectionSpeechEndThreshold: voiceml.Int(1200),
		MachineDetectionSilenceTimeout: voiceml.Int(5000), AmdStatusCallback: voiceml.String("https://e.test/amd"),
		AmdStatusCallbackMethod: voiceml.String("GET"),
	})
	if err != nil {
		t.Fatal(err)
	}
	got := parseForm(rec.requests[0].Body)
	want := map[string][]string{
		"Beep": {"onEnter"}, "WaitUrl": {""}, "WaitMethod": {"GET"}, "MaxParticipants": {"10"},
		"ConferenceRecord": {"record-from-start"}, "ConferenceTrim": {"do-not-trim"},
		"ConferenceRecordingStatusCallback":       {"https://e.test/cr"},
		"ConferenceRecordingStatusCallbackMethod": {"GET"},
		"ConferenceRecordingStatusCallbackEvent":  {"in-progress", "completed"},
		"Record":                                  {"true"}, "RecordingChannels": {"dual"}, "RecordingTrack": {"inbound"},
		"RecordingStatusCallback": {"https://e.test/r"}, "RecordingStatusCallbackMethod": {"GET"},
		"Trim": {"trim-silence"}, "MachineDetection": {"DetectMessageEnd"}, "MachineDetectionTimeout": {"30"},
		"MachineDetectionSpeechThreshold": {"2400"}, "MachineDetectionSpeechEndThreshold": {"1200"},
		"MachineDetectionSilenceTimeout": {"5000"}, "AmdStatusCallback": {"https://e.test/amd"},
		"AmdStatusCallbackMethod": {"GET"}, "From": {"+15005550006"}, "To": {"+15005550007"},
	}
	if !reflect.DeepEqual(map[string][]string(got), want) {
		t.Errorf("form:\n got  %v\n want %v", got, want)
	}
}

func TestUpdateParticipantAnnounceHoldFields(t *testing.T) {
	c, rec, done := newClient(t, ok200(), nil)
	defer done()
	_, err := c.Conferences.UpdateParticipant(context.Background(), "CF1", "CA1", voiceml.UpdateParticipantParams{
		AnnounceURL: voiceml.String("https://e.test/a"), AnnounceMethod: voiceml.String("GET"),
		HoldURL: voiceml.String("https://e.test/h"), HoldMethod: voiceml.String("POST"),
		BeepOnExit: voiceml.Bool(false), EndConferenceOnExit: voiceml.Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertWire(t, "body", string(rec.requests[0].Body),
		"AnnounceMethod=GET&AnnounceUrl=https%3A%2F%2Fe.test%2Fa&BeepOnExit=false&EndConferenceOnExit=true&HoldMethod=POST&HoldUrl=https%3A%2F%2Fe.test%2Fh")
}

func TestUpdateConferenceStatusOptional(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{})}, nil)
	defer done()
	ctx := context.Background()
	if _, err := c.Conferences.Update(ctx, "CF1", voiceml.UpdateConferenceParams{AnnounceURL: voiceml.String("https://e.test/a"), AnnounceMethod: voiceml.String("GET")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conferences.Update(ctx, "CF1", voiceml.UpdateConferenceParams{Status: voiceml.String("completed")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conferences.End(ctx, "CF1", nil); err != nil {
		t.Fatal(err)
	}
	assertWire(t, "announce", string(rec.requests[0].Body), "AnnounceMethod=GET&AnnounceUrl=https%3A%2F%2Fe.test%2Fa")
	assertWire(t, "status", string(rec.requests[1].Body), "Status=completed")
	assertWire(t, "end", string(rec.requests[2].Body), "Status=completed")
	if rec.requests[0].Method != "POST" || !strings.HasSuffix(rec.requests[0].Path, "/Conferences/CF1.json") {
		t.Errorf("request: %s %s", rec.requests[0].Method, rec.requests[0].Path)
	}
}

func TestIncomingPhoneNumberCallerIDLookupAndTypedRouting(t *testing.T) {
	steps := []handlerStep{}
	for i := 0; i < 3; i++ {
		steps = append(steps, jsonStep(200, map[string]any{}))
	}
	c, rec, done := newClient(t, steps, nil)
	defer done()
	ctx := context.Background()
	if _, err := c.IncomingPhoneNumbers.Create(ctx, voiceml.CreateIncomingPhoneNumberParams{PhoneNumber: "+15005550006", VoiceCallerIDLookup: voiceml.Bool(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.IncomingPhoneNumbers.Update(ctx, "PN1", voiceml.UpdateIncomingPhoneNumberParams{VoiceCallerIDLookup: voiceml.Bool(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.IncomingPhoneNumbers.CreateLocal(ctx, voiceml.CreateTypedIncomingPhoneNumberParams{
		PhoneNumber: "+15005550006", VoiceFallbackURL: voiceml.String("https://e.test/vf"), VoiceFallbackMethod: voiceml.String("GET"),
		SmsURL: voiceml.String("https://e.test/s"), SmsMethod: voiceml.String("GET"), SmsFallbackURL: voiceml.String("https://e.test/sf"),
		SmsFallbackMethod: voiceml.String("POST"), SmsApplicationSid: voiceml.String("AP1"), VoiceApplicationSid: voiceml.String("AP2"),
		StatusCallback: voiceml.String("https://e.test/sc"), StatusCallbackMethod: voiceml.String("GET"), VoiceCallerIDLookup: voiceml.Bool(true),
	}); err != nil {
		t.Fatal(err)
	}
	assertWire(t, "create", string(rec.requests[0].Body), "PhoneNumber=%2B15005550006&VoiceCallerIdLookup=true")
	assertWire(t, "update", string(rec.requests[1].Body), "VoiceCallerIdLookup=false")
	assertWire(t, "createLocal", string(rec.requests[2].Body),
		"PhoneNumber=%2B15005550006&SmsApplicationSid=AP1&SmsFallbackMethod=POST&SmsFallbackUrl=https%3A%2F%2Fe.test%2Fsf&SmsMethod=GET&SmsUrl=https%3A%2F%2Fe.test%2Fs&StatusCallback=https%3A%2F%2Fe.test%2Fsc&StatusCallbackMethod=GET&VoiceApplicationSid=AP2&VoiceCallerIdLookup=true&VoiceFallbackMethod=GET&VoiceFallbackUrl=https%3A%2F%2Fe.test%2Fvf")
}

func TestRecordingAudioRequestedChannels(t *testing.T) {
	audio := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write([]byte("RIFF"))
	}
	c, rec, done := newClient(t, []handlerStep{audio, audio}, nil)
	defer done()
	ctx := context.Background()
	d, err := c.Recordings.DownloadAudioWithParams(ctx, "RE1", &voiceml.RecordingAudioParams{RequestedChannels: voiceml.Int(1)})
	if err != nil {
		t.Fatal(err)
	}
	_ = d.Body.Close()
	d, err = c.Recordings.DownloadAudio(ctx, "RE1")
	if err != nil {
		t.Fatal(err)
	}
	_ = d.Body.Close()
	assertWire(t, "query", rec.requests[0].Query, "RequestedChannels=1")
	assertWire(t, "no params", rec.requests[1].Query, "")
	if !strings.HasSuffix(rec.requests[0].Path, "/Recordings/RE1.wav") {
		t.Errorf("path %s", rec.requests[0].Path)
	}
}

func TestAccountUpdateRetentionBackupEnabled(t *testing.T) {
	c, rec, done := newClient(t, ok200(), nil)
	defer done()
	if _, err := c.Accounts.Update(context.Background(), voiceml.UpdateAccountParams{RetentionBackupEnabled: voiceml.Bool(true)}); err != nil {
		t.Fatal(err)
	}
	assertWire(t, "body", string(rec.requests[0].Body), `{"RetentionBackupEnabled":true}`)
}

func TestMessagingServiceAdvancedOptOut(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{})}, func(o *voiceml.ClientOptions) {
		o.MessagingBaseURL = o.BaseURL
	})
	defer done()
	ctx := context.Background()
	if _, err := c.MessagingV1.Services.Create(ctx, voiceml.CreateMessagingServiceParams{FriendlyName: "alerts", AdvancedOptOut: voiceml.Bool(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MessagingV1.Services.Update(ctx, "MG1", voiceml.UpdateMessagingServiceParams{AdvancedOptOut: voiceml.Bool(false)}); err != nil {
		t.Fatal(err)
	}
	assertWire(t, "create", string(rec.requests[0].Body), "AdvancedOptOut=true&FriendlyName=alerts")
	assertWire(t, "update", string(rec.requests[1].Body), "AdvancedOptOut=false")
}

func TestV1ListCursorParams(t *testing.T) {
	steps := []handlerStep{}
	for i := 0; i < 5; i++ {
		steps = append(steps, jsonStep(200, map[string]any{}))
	}
	c, rec, done := newClient(t, steps, func(o *voiceml.ClientOptions) {
		o.ConversationsBaseURL = o.BaseURL
	})
	defer done()
	ctx := context.Background()
	page := voiceml.V1PageParams{PageSize: voiceml.Int(5), Page: voiceml.Int(2), PageToken: voiceml.String("PT abc")}
	if _, err := c.VoiceV1.ListByocTrunks(ctx, page); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Pricing.V2.Voice.Countries.List(ctx, page); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ConversationsV1.ListServiceBindings(ctx, "IS1", voiceml.ListServiceBindingsParams{Page: voiceml.Int(1), PageToken: voiceml.String("PT1")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ConversationsV1.ListParticipantConversations(ctx, voiceml.ListParticipantConversationsParams{Page: voiceml.Int(0), PageToken: voiceml.String("PT2")}); err != nil {
		t.Fatal(err)
	}
	// Assistants lists declare PageSize only; the cursor fields are not sent.
	if _, err := c.AssistantsV1.ListSessions(ctx, page); err != nil {
		t.Fatal(err)
	}
	assertWire(t, "byoc", rec.requests[0].Query, "Page=2&PageSize=5&PageToken=PT+abc")
	assertWire(t, "pricing v2", rec.requests[1].Query, "Page=2&PageSize=5&PageToken=PT+abc")
	assertWire(t, "bindings", rec.requests[2].Query, "Page=1&PageToken=PT1")
	assertWire(t, "participant conversations", rec.requests[3].Query, "Page=0&PageToken=PT2")
	assertWire(t, "assistants", rec.requests[4].Query, "PageSize=5")
}

func TestIdempotencyKeyHeaderOnDeclaredPOSTs(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{}), jsonStep(200, map[string]any{})}, func(o *voiceml.ClientOptions) {
		o.ConversationsBaseURL = o.BaseURL
	})
	defer done()
	ctx := voiceml.WithIdempotencyKey(context.Background(), "order-42")
	if key, ok := voiceml.IdempotencyKeyFromContext(ctx); !ok || key != "order-42" {
		t.Fatalf("IdempotencyKeyFromContext: %q %v", key, ok)
	}
	if _, err := c.Queues.Create(ctx, voiceml.CreateQueueParams{FriendlyName: "q"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Queues.Get(ctx, "QU1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Queues.Create(context.Background(), voiceml.CreateQueueParams{FriendlyName: "q"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.requests[0].Header.Values("Idempotency-Key"); !reflect.DeepEqual(got, []string{"order-42"}) {
		t.Errorf("POST header: %v", got)
	}
	if got := rec.requests[1].Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("GET carried Idempotency-Key %q", got)
	}
	if got := rec.requests[2].Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("POST without key carried %q", got)
	}
	// /v1 POSTs do not declare the header.
	if _, err := c.ConversationsV1.CreateService(ctx, voiceml.CreateServiceRequest{FriendlyName: "s"}); err != nil {
		t.Fatal(err)
	}
	if got := rec.requests[3].Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("/v1 POST carried Idempotency-Key %q", got)
	}
	empty := voiceml.WithIdempotencyKey(context.Background(), "")
	if _, ok := voiceml.IdempotencyKeyFromContext(empty); ok {
		t.Error("empty key should not be stored")
	}
}

// --- Response models. --------------------------------------------------------

func TestNotificationFetchDetailAndNulls(t *testing.T) {
	body := map[string]any{"sid": "NO1", "request_variables": "a=b", "response_body": "<x/>", "response_headers": nil}
	c, _, done := newClient(t, []handlerStep{jsonStep(200, body), jsonStep(200, body)}, nil)
	defer done()
	ctx := context.Background()
	n, err := c.Notifications.Get(ctx, "NO1")
	if err != nil {
		t.Fatal(err)
	}
	cn, err := c.Calls.GetNotification(ctx, "CA1", "NO1")
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range []*voiceml.NotificationFetch{n, cn} {
		if voiceml.StringValue(got.Sid) != "NO1" || got.RequestVariables == nil || *got.RequestVariables != "a=b" ||
			got.ResponseBody == nil || *got.ResponseBody != "<x/>" || got.ResponseHeaders != nil {
			t.Errorf("decoded %+v", got)
		}
	}
}

func TestApplicationPublicApplicationConnectEnabled(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want *bool
	}{
		{`{"public_application_connect_enabled":true}`, voiceml.Bool(true)},
		{`{"public_application_connect_enabled":false}`, voiceml.Bool(false)},
		{`{"public_application_connect_enabled":null}`, nil},
		{`{}`, nil},
	} {
		var a voiceml.Application
		if err := json.Unmarshal([]byte(tc.raw), &a); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a.PublicApplicationConnectEnabled, tc.want) {
			t.Errorf("%s: got %v", tc.raw, a.PublicApplicationConnectEnabled)
		}
	}
}

func TestNullableResponseFieldsDecodeNull(t *testing.T) {
	var call voiceml.Call
	if err := json.Unmarshal([]byte(`{"sid":null,"account_sid":"AC1","end_time":null}`), &call); err != nil {
		t.Fatal(err)
	}
	if call.Sid != nil || call.EndTime != nil || call.AccountSid == nil || *call.AccountSid != "AC1" {
		t.Errorf("decoded %+v", call)
	}
	var page voiceml.CallList
	if err := json.Unmarshal([]byte(`{"next_page_uri":null,"calls":[]}`), &page); err != nil {
		t.Fatal(err)
	}
	if page.NextPageURI != nil || page.HasNextPage() {
		t.Errorf("null next_page_uri: %v %v", page.NextPageURI, page.HasNextPage())
	}
	if err := json.Unmarshal([]byte(`{"next_page_uri":""}`), &page); err != nil {
		t.Fatal(err)
	}
	if page.HasNextPage() {
		t.Error("empty next_page_uri reported a next page")
	}
}

func TestValueHelpers(t *testing.T) {
	if voiceml.StringValue(nil) != "" || voiceml.StringValue(voiceml.String("x")) != "x" {
		t.Error("StringValue")
	}
	if voiceml.BoolValue(nil) || !voiceml.BoolValue(voiceml.Bool(true)) {
		t.Error("BoolValue")
	}
	if voiceml.IntValue(nil) != 0 || voiceml.IntValue(voiceml.Int(7)) != 7 {
		t.Error("IntValue")
	}
	d := voiceml.CallDirection("inbound")
	if voiceml.Value[voiceml.CallDirection](nil) != "" || voiceml.Value(&d) != "inbound" {
		t.Error("Value")
	}
}
