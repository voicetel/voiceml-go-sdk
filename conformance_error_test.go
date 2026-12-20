package voiceml_test

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

type expectedErrorFixture struct {
	status   int
	code     int
	message  string
	moreInfo string
	headers  map[string]string
}

// expectedErrorFixtures pins every error response currently in the canonical
// corpus. An error operation without an entry fails closed instead of being
// decoded into a successful resource or silently skipped.
var expectedErrorFixtures = map[string]expectedErrorFixture{
	"ListCall/validationAfterSid": {
		status: 400, code: 20001,
		message:  "The CallSid you supplied for AfterSid is invalid: garbage",
		moreInfo: "https://www.twilio.com/docs/errors/20001",
		headers:  map[string]string{"Content-Type": "application/json;charset=utf-8"},
	},
	"ListCall/authenticationMissing": {
		status: 401, code: 20003,
		message:  "Authentication Error - No credentials provided",
		moreInfo: "https://www.twilio.com/docs/errors/20003",
		headers: map[string]string{
			"Content-Type":        "application/json",
			"WWW-Authenticate":    "Basic realm=\"Twilio API\"",
			"X-Twilio-Error-Code": "20003",
		},
	},
	"CreateParticipant/conflictWhisperParticipantMissing": {
		status: 409, code: 16028,
		message:  "Participant to be whispered is not present in the conference",
		moreInfo: "https://www.twilio.com/docs/errors/16028",
		headers:  map[string]string{"Content-Type": "application/json;charset=utf-8"},
	},
	"voice.v1.ipRecords.create/authorizationClaimRefused": {
		status: 403, code: 20003,
		message:  "Not authorized to claim the specified IP address or CIDR block",
		moreInfo: "https://www.twilio.com/docs/errors/20003",
		headers:  map[string]string{"Content-Type": "application/json;charset=utf-8"},
	},
	"FetchRecording/notFound": {
		status: 404, code: 20404,
		message:  "The requested resource /2010-04-01/Accounts/<account>/Recordings/<RE#1>.json was not found",
		moreInfo: "https://www.twilio.com/docs/errors/20404",
		headers:  map[string]string{"Content-Type": "application/json;charset=utf-8"},
	},
}

func fixtureStatus(t *testing.T, entry conformanceEntry) int {
	t.Helper()
	status, err := strconv.Atoi(entry.Status)
	if err != nil {
		t.Fatalf("invalid fixture status %q: %v", entry.Status, err)
	}
	return status
}

func assertErrorFixture(t *testing.T, entry conformanceEntry, status int, data []byte) {
	t.Helper()

	key := entry.OperationID + "/" + entry.ExampleName
	expected, ok := expectedErrorFixtures[key]
	if !ok {
		t.Fatalf("no error expectation mapped for %s (HTTP %d)", key, status)
	}
	if status != expected.status {
		t.Errorf("HTTP status = %d, want %d", status, expected.status)
	}
	if !reflect.DeepEqual(entry.Headers, expected.headers) {
		t.Errorf("semantic headers = %#v, want %#v", entry.Headers, expected.headers)
	}

	var body voiceml.ErrorBody
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("decode error envelope: %v\nbody: %s", err, truncate(data))
	}
	if body.Status != expected.status {
		t.Errorf("error body status = %d, want %d", body.Status, expected.status)
	}
	if body.Code != expected.code {
		t.Errorf("error code = %d, want %d", body.Code, expected.code)
	}
	if body.Message != expected.message {
		t.Errorf("error message = %q, want %q", body.Message, expected.message)
	}
	if body.MoreInfo != expected.moreInfo {
		t.Errorf("more_info = %q, want %q", body.MoreInfo, expected.moreInfo)
	}
}
