package voiceml_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

const (
	v0916ConversationSid = "CHaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	v0916MessageSid      = "IMbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	v0916ServiceSid      = "IScccccccccccccccccccccccccccccccc"
	v0916UserSid         = "USdddddddddddddddddddddddddddddddd"
	v0916WebhookSid      = "WHeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
)

func v0916Client(t *testing.T, responses []handlerStep) (*voiceml.Client, *recorder, func()) {
	t.Helper()
	return newClient(t, responses, func(o *voiceml.ClientOptions) {
		o.ConversationsBaseURL = o.BaseURL
	})
}

func TestOpenAPI0916SourceSnapshot(t *testing.T) {
	spec := loadSpec(t)
	if spec.Version != "0.9.25" {
		t.Fatalf("spec version = %q, want 0.9.25", spec.Version)
	}
	paths := asMap(spec.root["paths"])
	if len(paths) != 207 || len(spec.Ops) != 366 {
		t.Fatalf("spec has %d paths and %d operations, want 207 and 366", len(paths), len(spec.Ops))
	}
	info := asMap(spec.root["info"])
	contact := asMap(info["contact"])
	if got := contact["url"]; got != "https://voiceml.voicetel.com" {
		t.Errorf("info.contact.url = %v", got)
	}
	servers := asSlice(spec.root["servers"])
	if len(servers) != 1 || asMap(servers[0])["url"] != "https://voiceml.voicetel.com" {
		t.Errorf("servers = %#v", servers)
	}
}

func TestOpenAPI0924BalanceDescriptions(t *testing.T) {
	spec := loadSpec(t)
	path := asMap(asMap(spec.root["paths"])["/2010-04-01/Accounts/{AccountSid}/Balance.json"])
	operation := asMap(path["get"])
	response := asMap(asMap(operation["responses"])["200"])
	media := asMap(asMap(response["content"])["application/json"])
	properties := asMap(asMap(media["schema"])["properties"])
	for name, want := range map[string]string{
		"balance":  "The balance of the Account, in units specified by the currency. Live from carrier billing when the billing bridge answers; otherwise the fallback stub value 0.00.",
		"currency": "The units of currency for the account balance. Live from carrier billing when the billing bridge answers; otherwise the fallback stub value USD.",
	} {
		if got := asMap(properties[name])["description"]; got != want {
			t.Errorf("%s description = %q, want %q", name, got, want)
		}
	}
}

func TestOpenAPI0916MessageChannelMetadata(t *testing.T) {
	payload := map[string]any{
		"conversation_sid": v0916ConversationSid,
		"message_sid":      v0916MessageSid,
		"type":             "sms",
		"data":             map[string]any{"num_segments": 1},
		"url":              "https://voiceml.voicetel.com/metadata",
	}
	c, rec, done := v0916Client(t, []handlerStep{
		jsonStep(http.StatusOK, payload),
		jsonStep(http.StatusOK, payload),
	})
	defer done()

	account, err := c.ConversationsV1.FetchMessageChannelMetadata(
		context.Background(), v0916ConversationSid, v0916MessageSid)
	if err != nil {
		t.Fatalf("FetchMessageChannelMetadata: %v", err)
	}
	service, err := c.ConversationsV1.FetchServiceMessageChannelMetadata(
		context.Background(), v0916ServiceSid, v0916ConversationSid, v0916MessageSid)
	if err != nil {
		t.Fatalf("FetchServiceMessageChannelMetadata: %v", err)
	}
	for name, got := range map[string]*voiceml.ConversationsV1ConversationMessageChannelMetadata{
		"account": account, "service": service,
	} {
		if voiceml.StringValue(got.ConversationSid) != v0916ConversationSid ||
			voiceml.StringValue(got.MessageSid) != v0916MessageSid ||
			voiceml.StringValue(got.Type) != "sms" || got.Data["num_segments"] != float64(1) {
			t.Errorf("%s metadata = %+v", name, got)
		}
	}

	wantPaths := []string{
		"/v1/Conversations/" + v0916ConversationSid + "/Messages/" + v0916MessageSid + "/ChannelMetadata",
		"/v1/Services/" + v0916ServiceSid + "/Conversations/" + v0916ConversationSid +
			"/Messages/" + v0916MessageSid + "/ChannelMetadata",
	}
	if len(rec.requests) != len(wantPaths) {
		t.Fatalf("got %d requests, want %d", len(rec.requests), len(wantPaths))
	}
	for i, req := range rec.requests {
		if req.Method != http.MethodGet || req.Path != wantPaths[i] || req.Query != "" || len(req.Body) != 0 {
			t.Errorf("request %d = %s %s?%s body=%q", i, req.Method, req.Path, req.Query, req.Body)
		}
		if req.Header.Get("Authorization") != basicAuthHeader() {
			t.Errorf("request %d Authorization = %q", i, req.Header.Get("Authorization"))
		}
	}
}

func TestOpenAPI0916ServiceUserConversationOperations(t *testing.T) {
	payload := map[string]any{
		"account_sid":             testAccountSid,
		"chat_service_sid":        v0916ServiceSid,
		"user_sid":                v0916UserSid,
		"conversation_sid":        v0916ConversationSid,
		"conversation_state":      "active",
		"notification_level":      "muted",
		"last_read_message_index": 7,
		"date_created":            "2026-12-22T09:00:00Z",
		"date_updated":            "2026-12-22T10:00:00Z",
		"url":                     "https://voiceml.voicetel.com/user-conversation",
	}
	c, rec, done := v0916Client(t, []handlerStep{
		jsonStep(http.StatusOK, payload),
		jsonStep(http.StatusOK, payload),
		jsonStep(http.StatusNoContent, nil),
	})
	defer done()

	fetched, err := c.ConversationsV1.FetchServiceUserConversation(
		context.Background(), v0916ServiceSid, v0916UserSid, v0916ConversationSid)
	if err != nil {
		t.Fatalf("FetchServiceUserConversation: %v", err)
	}
	updated, err := c.ConversationsV1.UpdateServiceUserConversation(
		context.Background(), v0916ServiceSid, v0916UserSid, v0916ConversationSid,
		voiceml.UpdateServiceUserConversationRequest{
			LastReadMessageIndex: voiceml.Int(7),
			LastReadTimestamp:    voiceml.String("2026-12-22T10:00:00Z"),
			NotificationLevel:    voiceml.String("muted"),
		})
	if err != nil {
		t.Fatalf("UpdateServiceUserConversation: %v", err)
	}
	if err := c.ConversationsV1.DeleteServiceUserConversation(
		context.Background(), v0916ServiceSid, v0916UserSid, v0916ConversationSid); err != nil {
		t.Fatalf("DeleteServiceUserConversation: %v", err)
	}
	for name, got := range map[string]*voiceml.ConversationsV1ServiceUserConversation{
		"fetched": fetched, "updated": updated,
	} {
		if voiceml.StringValue(got.UserSid) != v0916UserSid || got.NotificationLevel != "muted" ||
			voiceml.IntValue(got.LastReadMessageIndex) != 7 {
			t.Errorf("%s UserConversation = %+v", name, got)
		}
	}

	path := "/v1/Services/" + v0916ServiceSid + "/Users/" + v0916UserSid +
		"/Conversations/" + v0916ConversationSid
	if len(rec.requests) != 3 {
		t.Fatalf("got %d requests, want 3", len(rec.requests))
	}
	for i, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		if rec.requests[i].Method != method || rec.requests[i].Path != path || rec.requests[i].Query != "" {
			t.Errorf("request %d = %s %s?%s", i, rec.requests[i].Method, rec.requests[i].Path, rec.requests[i].Query)
		}
	}
	assertWire(t, "service UserConversation update", string(rec.requests[1].Body),
		"LastReadMessageIndex=7&LastReadTimestamp=2026-12-22T10%3A00%3A00Z&NotificationLevel=muted")
	if len(rec.requests[0].Body) != 0 || len(rec.requests[2].Body) != 0 {
		t.Errorf("GET/DELETE bodies = %q / %q, want empty", rec.requests[0].Body, rec.requests[2].Body)
	}
}

func TestOpenAPI0916ScopedWebhookConfigurationFields(t *testing.T) {
	c, rec, done := v0916Client(t, []handlerStep{
		jsonStep(http.StatusCreated, map[string]any{}),
		jsonStep(http.StatusOK, map[string]any{}),
		jsonStep(http.StatusCreated, map[string]any{}),
		jsonStep(http.StatusOK, map[string]any{}),
	})
	defer done()

	ctx := context.Background()
	if _, err := c.ConversationsV1.CreateScopedWebhook(ctx, v0916ConversationSid,
		voiceml.CreateScopedWebhookRequest{
			Target:                   "webhook",
			ConfigurationURL:         voiceml.String("https://example.com/hook"),
			ConfigurationMethod:      voiceml.String("POST"),
			ConfigurationFlowSid:     voiceml.String("FWaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			ConfigurationFilters:     []string{"onMessageAdded", "onMessageUpdated"},
			ConfigurationTriggers:    []string{"hello", "help"},
			ConfigurationReplayAfter: voiceml.Int(30),
		}); err != nil {
		t.Fatalf("CreateScopedWebhook: %v", err)
	}
	if _, err := c.ConversationsV1.UpdateScopedWebhook(ctx, v0916ConversationSid, v0916WebhookSid,
		voiceml.UpdateScopedWebhookRequest{
			ConfigurationURL:         voiceml.String("https://example.com/hook"),
			ConfigurationMethod:      voiceml.String("POST"),
			ConfigurationFlowSid:     voiceml.String("FWaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			ConfigurationFilters:     []string{"onMessageAdded", "onMessageUpdated"},
			ConfigurationTriggers:    []string{"hello", "help"},
			ConfigurationReplayAfter: voiceml.Int(30),
		}); err != nil {
		t.Fatalf("UpdateScopedWebhook: %v", err)
	}
	if _, err := c.ConversationsV1.CreateServiceScopedWebhook(ctx, v0916ServiceSid, v0916ConversationSid,
		voiceml.CreateServiceScopedWebhookRequest{
			Target:                   "webhook",
			ConfigurationURL:         voiceml.String("https://example.com/hook"),
			ConfigurationMethod:      voiceml.String("POST"),
			ConfigurationFlowSid:     voiceml.String("FWaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			ConfigurationFilters:     []string{"onMessageAdded", "onMessageUpdated"},
			ConfigurationTriggers:    []string{"hello", "help"},
			ConfigurationReplayAfter: voiceml.Int(30),
		}); err != nil {
		t.Fatalf("CreateServiceScopedWebhook: %v", err)
	}
	if _, err := c.ConversationsV1.UpdateServiceScopedWebhook(ctx, v0916ServiceSid, v0916ConversationSid, v0916WebhookSid,
		voiceml.UpdateServiceScopedWebhookRequest{
			ConfigurationURL:         voiceml.String("https://example.com/hook"),
			ConfigurationMethod:      voiceml.String("POST"),
			ConfigurationFlowSid:     voiceml.String("FWaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			ConfigurationFilters:     []string{"onMessageAdded", "onMessageUpdated"},
			ConfigurationTriggers:    []string{"hello", "help"},
			ConfigurationReplayAfter: voiceml.Int(30),
		}); err != nil {
		t.Fatalf("UpdateServiceScopedWebhook: %v", err)
	}

	wantPaths := []string{
		"/v1/Conversations/" + v0916ConversationSid + "/Webhooks",
		"/v1/Conversations/" + v0916ConversationSid + "/Webhooks/" + v0916WebhookSid,
		"/v1/Services/" + v0916ServiceSid + "/Conversations/" + v0916ConversationSid + "/Webhooks",
		"/v1/Services/" + v0916ServiceSid + "/Conversations/" + v0916ConversationSid + "/Webhooks/" + v0916WebhookSid,
	}
	if len(rec.requests) != 4 {
		t.Fatalf("got %d requests, want 4", len(rec.requests))
	}
	for i, req := range rec.requests {
		if req.Method != http.MethodPost || req.Path != wantPaths[i] {
			t.Errorf("request %d = %s %s", i, req.Method, req.Path)
		}
		form, err := url.ParseQuery(string(req.Body))
		if err != nil {
			t.Fatalf("request %d form: %v", i, err)
		}
		if !reflect.DeepEqual(form["Configuration.Filters"], []string{"onMessageAdded", "onMessageUpdated"}) ||
			!reflect.DeepEqual(form["Configuration.Triggers"], []string{"hello", "help"}) ||
			form.Get("Configuration.ReplayAfter") != "30" ||
			form.Get("Configuration.Url") != "https://example.com/hook" ||
			form.Get("Configuration.Method") != "POST" ||
			form.Get("Configuration.FlowSid") != "FWaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
			t.Errorf("request %d form = %v", i, form)
		}
		if !strings.Contains(string(req.Body), "Configuration.Filters=onMessageAdded&Configuration.Filters=onMessageUpdated") ||
			!strings.Contains(string(req.Body), "Configuration.Triggers=hello&Configuration.Triggers=help") {
			t.Errorf("request %d does not preserve dotted repeated fields: %s", i, req.Body)
		}
		wantTarget := "webhook"
		if i%2 == 1 {
			wantTarget = ""
		}
		if form.Get("Target") != wantTarget {
			t.Errorf("request %d Target = %q, want %q", i, form.Get("Target"), wantTarget)
		}
	}
}

func TestOpenAPI0916NullableReceiptStatusAndAddressListKey(t *testing.T) {
	var account voiceml.ConversationsV1ConversationMessageReceipt
	if err := json.Unmarshal([]byte(`{"status":null}`), &account); err != nil {
		t.Fatal(err)
	}
	var service voiceml.ConversationsV1ServiceConversationMessageReceipt
	if err := json.Unmarshal([]byte(`{"status":null}`), &service); err != nil {
		t.Fatal(err)
	}
	if account.Status != nil || service.Status != nil {
		t.Fatalf("null statuses decoded as %v and %v", account.Status, service.Status)
	}
	for _, typ := range []reflect.Type{
		reflect.TypeOf(account), reflect.TypeOf(service),
	} {
		field, ok := typ.FieldByName("Status")
		if !ok || field.Type.Kind() != reflect.Ptr {
			t.Errorf("%s.Status is not a pointer", typ)
		}
	}

	var list voiceml.ConversationsV1ConfigAddressList
	body := []byte(`{"address_configurations":[{"sid":"IGffffffffffffffffffffffffffffffff"}],"meta":{}}`)
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.AddressConfigurations) != 1 ||
		voiceml.StringValue(list.AddressConfigurations[0].Sid) != "IGffffffffffffffffffffffffffffffff" {
		t.Fatalf("AddressConfigurations = %+v", list.AddressConfigurations)
	}
	if _, ok := reflect.TypeOf(list).FieldByName("Addresses"); ok {
		t.Error("obsolete Addresses field remains on ConversationsV1ConfigAddressList")
	}
}

func TestOpenAPI0916ProvisionCodeExampleAndConstraints(t *testing.T) {
	spec := loadSpec(t)
	schemas := asMap(asMap(spec.root["components"])["schemas"])
	properties := asMap(asMap(schemas["SipProvisionCode"])["properties"])
	code := asMap(properties["code"])
	if code["example"] != "AB23-CDEF" || code["minLength"] != float64(9) || code["maxLength"] != float64(9) {
		t.Fatalf("SipProvisionCode.code = %#v", code)
	}
	pattern, ok := code["pattern"].(string)
	if !ok || !regexp.MustCompile(pattern).MatchString("AB23-CDEF") {
		t.Fatalf("valid provisioning example does not match pattern %q", pattern)
	}
}

func TestServiceWebhookConfigurationMethodCanBeNull(t *testing.T) {
	var cfg voiceml.ConversationsV1ServiceWebhookConfiguration
	if err := json.Unmarshal([]byte(`{"method":null}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Method != nil {
		t.Fatalf("method = %v, want nil for a JSON null", cfg.Method)
	}
	field, ok := reflect.TypeOf(cfg).FieldByName("Method")
	if !ok || field.Type.Kind() != reflect.Ptr {
		t.Fatalf("Method is not a pointer: %v", field.Type)
	}
}
