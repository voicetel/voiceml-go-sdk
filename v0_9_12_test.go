package voiceml_test

import (
	"context"
	"net/http"
	"testing"
)

func TestOpenAPI0912DeleteArchivedCall(t *testing.T) {
	const callSid = "CA0123456789abcdef0123456789abcdef"
	c, rec, closeServer := newClient(t, []handlerStep{
		plainStep(http.StatusNoContent, "", nil),
	}, nil)
	defer closeServer()

	if err := c.VoiceV1.DeleteArchivedCall(context.Background(), "2026-12-21", callSid); err != nil {
		t.Fatalf("DeleteArchivedCall: %v", err)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("got %d requests, want 1", len(rec.requests))
	}
	got := rec.requests[0]
	wantPath := "/v1/Archives/2026-12-21/Calls/" + callSid
	if got.Method != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", got.Method)
	}
	if got.Path != wantPath {
		t.Errorf("path = %q, want %q", got.Path, wantPath)
	}
	if len(got.Body) != 0 {
		t.Errorf("body = %q, want empty", got.Body)
	}
	if got.Header.Get("Authorization") != basicAuthHeader() {
		t.Errorf("Authorization = %q, want Basic credentials", got.Header.Get("Authorization"))
	}
}

func TestOpenAPI0912ExportDays(t *testing.T) {
	c, calls := threeHosts(t)
	ctx := context.Background()

	if _, err := c.VoiceV1.ListExportDays(ctx); err != nil {
		t.Fatalf("ListExportDays: %v", err)
	}
	if len(*calls) != 1 {
		t.Fatalf("ListExportDays sent %d requests, want 1", len(*calls))
	}
	got := (*calls)[0]
	if got.auth != basicAuthHeader() {
		t.Errorf("ListExportDays Authorization = %q, want Basic credentials", got.auth)
	}
	got.auth = ""
	want := wireCall{host: "default", method: http.MethodGet, uri: "/v1/Exports/Calls/Days"}
	if got != want {
		t.Errorf("ListExportDays request:\n got  %+v\n want %+v", got, want)
	}

	*calls = nil
	download, err := c.VoiceV1.FetchExportDay(ctx, "2026-12-21")
	if err != nil {
		t.Fatalf("FetchExportDay: %v", err)
	}
	if download == nil {
		t.Fatal("FetchExportDay returned a nil Download")
	}
	_ = download.Body.Close()
	if len(*calls) != 1 {
		t.Fatalf("FetchExportDay sent %d requests, want 1", len(*calls))
	}
	got = (*calls)[0]
	if got.auth != basicAuthHeader() {
		t.Errorf("FetchExportDay Authorization = %q, want Basic credentials", got.auth)
	}
	got.auth = ""
	want = wireCall{host: "default", method: http.MethodGet, uri: "/v1/Exports/Calls/Days/2026-12-21"}
	if got != want {
		t.Errorf("FetchExportDay request:\n got  %+v\n want %+v", got, want)
	}
}
