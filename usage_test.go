package voiceml_test

import (
	"context"
	"net/http"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

func TestUsageCategoryOpenString(t *testing.T) {
	for _, category := range []string{"calleridlookups", "sms-inbound-shortcode"} {
		t.Run(category, func(t *testing.T) {
			var queryCategory string
			c, _, cleanup := newClient(t, []handlerStep{func(w http.ResponseWriter, r *http.Request) {
				queryCategory = r.URL.Query().Get("Category")
				jsonStep(http.StatusOK, map[string]any{
					"usage_records": []map[string]string{{"category": category}},
				})(w, r)
			}}, nil)
			defer cleanup()

			records, err := c.UsageRecords.List(context.Background(), voiceml.ListUsageRecordsParams{Category: category})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if queryCategory != category {
				t.Errorf("query Category = %q, want %q", queryCategory, category)
			}
			if len(records.UsageRecords) != 1 {
				t.Fatalf("len(UsageRecords) = %d, want 1", len(records.UsageRecords))
			}
			if got := records.UsageRecords[0].Category; voiceml.StringValue(got) != category {
				t.Errorf("UsageRecord.Category = %q, want %q", voiceml.StringValue(got), category)
			}
		})
	}
}
