package voiceml_test

import (
	"context"
	"net/http"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

func TestOpenAPI0913CreateProvisionCode(t *testing.T) {
	payload := map[string]any{
		"sid":        "PG77777777777777777777777777777777",
		"code":       "AB23-CDEF",
		"expires_at": "2027-01-21T10:00:00Z",
	}
	c, rec, done := newClient(t, []handlerStep{
		jsonStep(http.StatusCreated, payload),
		jsonStep(http.StatusCreated, payload),
	}, nil)
	defer done()

	path := "/2010-04-01/Accounts/" + testAccountSid + "/SIP/CredentialLists/" + sipCLSid +
		"/Credentials/" + sipCRSid + "/ProvisionCodes.json"
	ctx := voiceml.WithIdempotencyKey(context.Background(), "mint-1")
	code, err := c.SIP.CredentialLists.CreateProvisionCode(ctx, sipCLSid, sipCRSid,
		voiceml.CreateSIPProvisionCodeParams{Domain: "acme"})
	if err != nil {
		t.Fatalf("CreateProvisionCode: %v", err)
	}
	if code.Sid != "PG77777777777777777777777777777777" ||
		code.Code != "AB23-CDEF" ||
		code.ExpiresAt != "2027-01-21T10:00:00Z" {
		t.Fatalf("CreateProvisionCode response = %+v", code)
	}

	if _, err := c.SIP.CredentialLists.CreateProvisionCode(context.Background(), sipCLSid, sipCRSid,
		voiceml.CreateSIPProvisionCodeParams{Domain: "acme.vml.voice.tel"}); err != nil {
		t.Fatalf("CreateProvisionCode with full domain: %v", err)
	}
	if len(rec.requests) != 2 {
		t.Fatalf("got %d requests, want 2", len(rec.requests))
	}
	for i, wantBody := range []string{"Domain=acme", "Domain=acme.vml.voice.tel"} {
		got := rec.requests[i]
		if got.Method != http.MethodPost || got.Path != path {
			t.Errorf("request %d = %s %s, want POST %s", i, got.Method, got.Path, path)
		}
		assertWire(t, "provision-code form", string(got.Body), wantBody)
		if got.Query != "" {
			t.Errorf("request %d query = %q, want empty", i, got.Query)
		}
		if got.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("request %d Content-Type = %q", i, got.Header.Get("Content-Type"))
		}
		if got.Header.Get("Authorization") != basicAuthHeader() {
			t.Errorf("request %d Authorization = %q, want Basic credentials", i, got.Header.Get("Authorization"))
		}
	}
	if got := rec.requests[0].Header.Get("Idempotency-Key"); got != "mint-1" {
		t.Errorf("Idempotency-Key = %q, want mint-1", got)
	}
	if got := rec.requests[1].Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("unkeyed request Idempotency-Key = %q, want absent", got)
	}
}
