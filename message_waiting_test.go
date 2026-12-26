package voiceml_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

func sipMessageWaitingPayload() map[string]any {
	return map[string]any{
		"account_sid":      testAccountSid,
		"domain_sid":       sipDomainSid,
		"username":         "alice+1",
		"new_messages":     3,
		"old_messages":     1,
		"messages_waiting": true,
		"date_updated":     "Sat, 26 Dec 2026 12:00:00 +0000",
		"uri":              "/2010-04-01/Accounts/" + testAccountSid + "/SIP/Domains/" + sipDomainSid + "/MessageWaiting/alice+1.json",
	}
}

func TestSIPMessageWaiting(t *testing.T) {
	c, rec, done := newClient(t, []handlerStep{
		jsonStep(http.StatusOK, sipMessageWaitingPayload()),
		jsonStep(http.StatusCreated, sipMessageWaitingPayload()),
		jsonStep(http.StatusOK, sipMessageWaitingPayload()),
		plainStep(http.StatusNoContent, "", nil),
		jsonStep(http.StatusNotFound, map[string]any{
			"code": 20404, "message": "The requested resource was not found", "status": 404,
		}),
	}, nil)
	defer done()
	ctx := context.Background()
	const username = "alice+1"
	base := "/2010-04-01/Accounts/" + testAccountSid + "/SIP/Domains/" + sipDomainSid + "/MessageWaiting/"
	plain, escaped := base+"alice+1.json", base+"alice%2B1.json"

	got, err := c.SIP.Domains.FetchMessageWaiting(ctx, sipDomainSid, username)
	if err != nil || voiceml.StringValue(got.Username) != username || voiceml.IntValue(got.NewMessages) != 3 ||
		voiceml.IntValue(got.OldMessages) != 1 || got.MessagesWaiting == nil || !*got.MessagesWaiting {
		t.Fatalf("FetchMessageWaiting = %+v err=%v", got, err)
	}
	if r := rec.requests[0]; r.Method != http.MethodGet || r.Path != plain || r.RawPath != escaped || r.Query != "" || len(r.Body) != 0 {
		t.Errorf("Fetch request = %s %s?%s body=%q", r.Method, r.Path, r.Query, r.Body)
	}

	// POST carries the form counts and must not send Idempotency-Key (the
	// operation does not declare it), even when the context has a key.
	newCount, oldCount := 4, 2
	ctxWithKey := voiceml.WithIdempotencyKey(ctx, "mwi-op-1")
	up, err := c.SIP.Domains.UpdateMessageWaiting(ctxWithKey, sipDomainSid, username, voiceml.UpdateSIPMessageWaitingParams{
		NewMessages: &newCount, OldMessages: &oldCount,
	})
	if err != nil || voiceml.IntValue(up.NewMessages) != 3 {
		t.Fatalf("UpdateMessageWaiting = %+v err=%v", up, err)
	}
	if r := rec.requests[1]; r.Method != http.MethodPost || r.Path != plain || r.RawPath != escaped || r.Query != "" ||
		r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || string(r.Body) != "NewMessages=4&OldMessages=2" {
		t.Errorf("Update request = %s %s?%s ct=%q body=%q", r.Method, r.Path, r.Query, r.Header.Get("Content-Type"), r.Body)
	}
	if key := rec.requests[1].Header.Get("Idempotency-Key"); key != "" {
		t.Errorf("Update Idempotency-Key = %q, want absent", key)
	}

	// Only NewMessages omits OldMessages from the form.
	onlyNew := 5
	if _, err := c.SIP.Domains.UpdateMessageWaiting(ctx, sipDomainSid, username, voiceml.UpdateSIPMessageWaitingParams{NewMessages: &onlyNew}); err != nil {
		t.Fatalf("UpdateMessageWaiting one count: %v", err)
	}
	body, _ := url.ParseQuery(string(rec.requests[2].Body))
	if body.Get("NewMessages") != "5" || body.Has("OldMessages") || len(body) != 1 {
		t.Errorf("one-count body = %v", body)
	}

	if err := c.SIP.Domains.DeleteMessageWaiting(ctx, sipDomainSid, username); err != nil {
		t.Fatalf("DeleteMessageWaiting: %v", err)
	}
	if r := rec.requests[3]; r.Method != http.MethodDelete || r.Path != plain || r.RawPath != escaped || r.Query != "" || len(r.Body) != 0 {
		t.Errorf("Delete request = %s %s?%s body=%q", r.Method, r.Path, r.Query, r.Body)
	}
	err = c.SIP.Domains.DeleteMessageWaiting(ctx, sipDomainSid, username)
	var apiErr *voiceml.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 20404 || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("404 DeleteMessageWaiting = %v, want APIError 20404/404", err)
	}

	// Invalid path segments are rejected client-side without a request.
	for _, bad := range []string{"", ".", ".."} {
		if _, err := c.SIP.Domains.FetchMessageWaiting(ctx, sipDomainSid, bad); err == nil {
			t.Errorf("FetchMessageWaiting username %q: expected validation error", bad)
		}
		if _, err := c.SIP.Domains.UpdateMessageWaiting(ctx, sipDomainSid, bad, voiceml.UpdateSIPMessageWaitingParams{NewMessages: &onlyNew}); err == nil {
			t.Errorf("UpdateMessageWaiting username %q: expected validation error", bad)
		}
		if err := c.SIP.Domains.DeleteMessageWaiting(ctx, sipDomainSid, bad); err == nil {
			t.Errorf("DeleteMessageWaiting username %q: expected validation error", bad)
		}
	}
	if len(rec.requests) != 5 {
		t.Fatalf("invalid usernames sent HTTP requests: total %d, want 5", len(rec.requests))
	}
}
