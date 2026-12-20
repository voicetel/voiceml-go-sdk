// Response-fixture conformance tests against the private fixture corpus.
//
// These tests are SKIPPED, with a visible reason, unless
// VOICEML_CONFORMANCE_FIXTURES points at the server team's conformance
// fixture corpus (it is not public). They load each canonical response
// example from the corpus and json.Unmarshal it into the matching SDK
// resource type. If decoding fails, the type model has drifted from the
// documented wire format — fix the SDK, not the fixture.
//
// The public, always-on equivalent is the spec contract test in
// contract_test.go / contract_models_test.go.
//
// Run:
//
//	VOICEML_CONFORMANCE_FIXTURES=/path/to/conformance-fixtures \
//	  go test ./... -run TestTwilioFixtureConformance

package voiceml_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

type conformanceEntry struct {
	Resource    string            `json:"resource"`
	Method      string            `json:"method"`
	Status      string            `json:"status"`
	OperationID string            `json:"operation_id"`
	ExampleName string            `json:"example_name"`
	Path        string            `json:"path"`
	File        string            `json:"file"`
	Headers     map[string]string `json:"headers"`
}

func TestTwilioFixtureConformance(t *testing.T) {
	root := os.Getenv("VOICEML_CONFORMANCE_FIXTURES")
	if root == "" {
		t.Skip("VOICEML_CONFORMANCE_FIXTURES not set: the private response-fixture corpus is not available; the spec contract tests cover response models")
	}

	indexBody, err := os.ReadFile(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatalf("read index.json: %v", err)
	}
	var entries []conformanceEntry
	if err := json.Unmarshal(indexBody, &entries); err != nil {
		t.Fatalf("decode index.json: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("empty fixture corpus")
	}
	errorCount := 0
	for _, entry := range entries {
		if fixtureStatus(t, entry) >= 400 {
			errorCount++
		}
	}
	if errorCount != len(expectedErrorFixtures) {
		t.Fatalf("error fixture count = %d, want %d explicit expectations", errorCount, len(expectedErrorFixtures))
	}

	t.Logf("running conformance against %d fixtures from %s", len(entries), root)

	for _, e := range entries {
		e := e
		name := e.Resource + "/" + e.OperationID
		if e.ExampleName != "" {
			name += "/" + e.ExampleName
		}
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(root, e.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			status := fixtureStatus(t, e)
			if status >= 400 {
				assertErrorFixture(t, e, status, data)
				return
			}
			target := pickConformanceTarget(e.OperationID)
			if target == nil {
				t.Fatalf("no SDK type mapped for operation %s", e.OperationID)
			}
			if err := json.Unmarshal(data, target); err != nil {
				t.Errorf("decode into %T: %v\nbody: %s", target, err, truncate(data))
				return
			}
			assertKeyFields(t, e.OperationID, target)
		})
	}
}

// pickConformanceTarget returns a pointer to a freshly allocated SDK model
// for every supported response operation. An unknown operation returns nil;
// the caller fails the fixture instead of silently reducing corpus coverage.
func pickConformanceTarget(opID string) any {
	switch opID {
	case "FetchAccount", "UpdateAccount":
		return &voiceml.Account{}
	case "FetchBalance":
		return &voiceml.Balance{}

	case "CreateApplication", "FetchApplication", "UpdateApplication":
		return &voiceml.Application{}
	case "ListApplication":
		return &voiceml.ApplicationList{}

	case "CreateCall", "FetchCall", "UpdateCall":
		return &voiceml.Call{}
	case "ListCall":
		return &voiceml.CallList{}
	case "CreatePayments", "UpdatePayments":
		return &voiceml.CallPayment{}
	case "CreateUserDefinedMessage":
		return &voiceml.UserDefinedMessage{}
	case "CreateUserDefinedMessageSubscription":
		return &voiceml.UserDefinedMessageSubscription{}
	case "ListCallEvent":
		return &voiceml.CallEventList{}
	case "ListCallNotification", "ListNotification":
		return &voiceml.NotificationList{}
	case "FetchCallNotification", "FetchNotification":
		return &voiceml.Notification{}

	case "CreateStream", "UpdateStream":
		return &voiceml.Stream{}
	case "CreateSiprec", "UpdateSiprec":
		return &voiceml.SiprecSession{}
	case "CreateRealtimeTranscription", "UpdateRealtimeTranscription":
		return &voiceml.CallTranscription{}

	case "CreateCallRecording", "FetchCallRecording", "UpdateCallRecording",
		"FetchRecording", "FetchConferenceRecording", "UpdateConferenceRecording":
		return &voiceml.Recording{}
	case "ListCallRecording", "ListRecording", "ListConferenceRecording":
		return &voiceml.RecordingList{}
	case "FetchRecordingTranscription", "FetchTranscription":
		return &voiceml.Transcription{}
	case "ListRecordingTranscription", "ListTranscription":
		return &voiceml.TranscriptionList{}

	case "FetchConference", "UpdateConference":
		return &voiceml.Conference{}
	case "ListConference":
		return &voiceml.ConferenceList{}
	case "CreateParticipant", "FetchParticipant", "UpdateParticipant":
		return &voiceml.Participant{}
	case "ListParticipant":
		return &voiceml.ParticipantList{}

	case "CreateQueue", "FetchQueue", "UpdateQueue":
		return &voiceml.Queue{}
	case "ListQueue":
		return &voiceml.QueueList{}
	case "FetchMember", "UpdateMember":
		return &voiceml.QueueMember{}
	case "ListMember":
		return &voiceml.QueueMemberList{}

	case "CreateIncomingPhoneNumber", "CreateIncomingPhoneNumberLocal",
		"CreateIncomingPhoneNumberMobile", "CreateIncomingPhoneNumberTollFree",
		"FetchIncomingPhoneNumber", "UpdateIncomingPhoneNumber":
		return &voiceml.IncomingPhoneNumber{}
	case "ListIncomingPhoneNumber", "ListIncomingPhoneNumberLocal",
		"ListIncomingPhoneNumberMobile", "ListIncomingPhoneNumberTollFree":
		return &voiceml.IncomingPhoneNumbersList{}

	case "CreateNewKey":
		return &voiceml.NewKey{}
	case "FetchKey", "UpdateKey":
		return &voiceml.Key{}
	case "ListKey":
		return &voiceml.KeyList{}

	case "CreateMessage", "FetchMessage", "UpdateMessage":
		return &voiceml.Message{}
	case "ListMessage":
		return &voiceml.MessageList{}
	case "CreateMessageFeedback":
		return &voiceml.MessageFeedback{}
	case "FetchMedia":
		return &voiceml.MessageMedia{}
	case "ListMedia":
		return &voiceml.MessageMediaList{}

	case "CreateValidationRequest":
		return &voiceml.ValidationRequest{}
	case "FetchOutgoingCallerId", "UpdateOutgoingCallerId":
		return &voiceml.OutgoingCallerID{}
	case "ListOutgoingCallerId":
		return &voiceml.OutgoingCallerIDList{}

	case "CreateSipAuthCallsCredentialListMapping", "FetchSipAuthCallsCredentialListMapping",
		"CreateSipAuthCallsIpAccessControlListMapping", "FetchSipAuthCallsIpAccessControlListMapping",
		"CreateSipAuthRegistrationsCredentialListMapping", "FetchSipAuthRegistrationsCredentialListMapping":
		return &voiceml.SIPAuthDomainMapping{}
	case "ListSipAuthCallsCredentialListMapping", "ListSipAuthCallsIpAccessControlListMapping",
		"ListSipAuthRegistrationsCredentialListMapping":
		return &voiceml.SIPAuthDomainMappingList{}

	case "CreateSipCredentialListMapping", "FetchSipCredentialListMapping",
		"CreateSipIpAccessControlListMapping", "FetchSipIpAccessControlListMapping":
		return &voiceml.SIPDomainMapping{}
	case "ListSipCredentialListMapping":
		return &voiceml.SIPCredentialListMappingList{}
	case "ListSipIpAccessControlListMapping":
		return &voiceml.SIPIpAccessControlListMappingList{}

	case "CreateSipCredentialList", "FetchSipCredentialList", "UpdateSipCredentialList":
		return &voiceml.SIPCredentialList{}
	case "ListSipCredentialList":
		return &voiceml.SIPCredentialListList{}
	case "CreateSipCredential", "FetchSipCredential", "UpdateSipCredential":
		return &voiceml.SIPCredential{}
	case "ListSipCredential":
		return &voiceml.SIPCredentialPage{}
	case "CreateSipDomain", "FetchSipDomain", "UpdateSipDomain":
		return &voiceml.SIPDomain{}
	case "ListSipDomain":
		return &voiceml.SIPDomainList{}
	case "CreateSipIpAccessControlList", "FetchSipIpAccessControlList", "UpdateSipIpAccessControlList":
		return &voiceml.SIPIpAccessControlList{}
	case "ListSipIpAccessControlList":
		return &voiceml.SIPIpAccessControlListList{}
	case "CreateSipIpAddress", "FetchSipIpAddress", "UpdateSipIpAddress":
		return &voiceml.SIPIpAddress{}
	case "ListSipIpAddress":
		return &voiceml.SIPIpAddressList{}

	case "ListUsageRecord", "ListUsageRecordAllTime", "ListUsageRecordDaily",
		"ListUsageRecordLastMonth", "ListUsageRecordMonthly", "ListUsageRecordThisMonth",
		"ListUsageRecordToday", "ListUsageRecordYearly", "ListUsageRecordYesterday":
		return &voiceml.UsageRecordList{}
	}
	return nil
}

// assertKeyFields checks that core Twilio fields are populated after
// decoding. Models without a case here are still decoded above and checked
// field-by-field against the spec by TestSpecContractResponseModels.
func assertKeyFields(t *testing.T, opID string, target any) {
	t.Helper()
	switch v := target.(type) {
	case *voiceml.Call:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Call.Sid empty")
		}
		if voiceml.StringValue(v.AccountSid) == "" {
			t.Error("Call.AccountSid empty")
		}
	case *voiceml.CallList:
		// Empty list responses are valid; assert envelope URI is populated
		// (Twilio sets this on every list response, even empty).
		if v.URI == "" {
			t.Error("CallList.URI empty (expected on every Twilio list response)")
		}
	case *voiceml.Conference:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Conference.Sid empty")
		}
	case *voiceml.Recording:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Recording.Sid empty")
		}
	case *voiceml.Queue:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Queue.Sid empty")
		}
	case *voiceml.Application:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Application.Sid empty")
		}
	case *voiceml.IncomingPhoneNumber:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("IncomingPhoneNumber.Sid empty")
		}
	case *voiceml.Participant:
		// Participant.Sid is CallSid; assert it is set.
		if voiceml.StringValue(v.CallSid) == "" {
			t.Error("Participant.CallSid empty")
		}
	case *voiceml.Stream:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Stream.Sid empty")
		}
	case *voiceml.SiprecSession:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("SiprecSession.Sid empty")
		}
	case *voiceml.CallTranscription:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("CallTranscription.Sid empty")
		}
	case *voiceml.Message:
		if voiceml.StringValue(v.Sid) == "" {
			t.Error("Message.Sid empty")
		}
		if voiceml.StringValue(v.AccountSid) == "" {
			t.Error("Message.AccountSid empty")
		}
	case *voiceml.MessageList:
		if v.URI == "" {
			t.Error("MessageList.URI empty")
		}
	}
}

func truncate(b []byte) string {
	const max = 200
	if len(b) <= max {
		return string(b)
	}
	return string(b[:max]) + "...(" + itoa(len(b)-max) + " more bytes)"
}

func itoa(n int) string {
	// avoid strconv import to keep this file's imports tight
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
