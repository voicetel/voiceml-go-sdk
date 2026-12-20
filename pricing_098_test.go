package voiceml_test

// Pricing v1 phone-number country body for canonical 0.9.8 (callBroadcast
// #721): every field of the PricingPhoneNumberCountry schema is nullable, because an
// IsoCountry with no pricing data answers 200 with an all-null body rather
// than a 404.

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

func TestPricingV1PhoneNumberCountryUnknownIsoAllNull(t *testing.T) {
	body := map[string]any{
		"country": nil, "iso_country": nil, "phone_number_prices": nil,
		"price_unit": nil, "url": nil,
	}
	c, rec, done := newClient(t, []handlerStep{jsonStep(200, body)}, nil)
	defer done()
	got, err := c.Pricing.V1.PhoneNumbers.Countries.Fetch(context.Background(), "ZZ")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if rec.requests[0].Method != "GET" || rec.requests[0].Path != "/v1/PhoneNumbers/Countries/ZZ" {
		t.Fatalf("request: %s %s", rec.requests[0].Method, rec.requests[0].Path)
	}
	if got.Country != nil || got.IsoCountry != nil || got.PhoneNumberPrices != nil ||
		got.PriceUnit != nil || got.URL != nil {
		t.Errorf("all-null body: want every field nil, got %+v", got)
	}
	if voiceml.StringValue(got.Country) != "" || voiceml.StringValue(got.URL) != "" {
		t.Errorf("StringValue of nil fields must be empty")
	}
}

func TestPricingV1PhoneNumberCountryPopulated(t *testing.T) {
	body := map[string]any{
		"country": "United States", "iso_country": "US",
		"phone_number_prices": []any{map[string]any{
			"number_type": "local", "base_price": "1.15", "current_price": "1.15",
		}},
		"price_unit": "USD", "url": "https://pricing.twilio.com/v1/PhoneNumbers/Countries/US",
	}
	c, _, done := newClient(t, []handlerStep{jsonStep(200, body)}, nil)
	defer done()
	got, err := c.Pricing.V1.PhoneNumbers.Countries.Fetch(context.Background(), "US")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if voiceml.StringValue(got.Country) != "United States" || voiceml.StringValue(got.IsoCountry) != "US" ||
		voiceml.StringValue(got.PriceUnit) != "USD" ||
		voiceml.StringValue(got.URL) != "https://pricing.twilio.com/v1/PhoneNumbers/Countries/US" {
		t.Errorf("populated body: got %+v", got)
	}
	if len(got.PhoneNumberPrices) != 1 {
		t.Fatalf("phone_number_prices: want 1 entry, got %d", len(got.PhoneNumberPrices))
	}
}

// The vendored fixture is the contract: pin that it declares all five
// properties nullable, so a fixture regression is caught here as well as by
// the generic nullability contract test.
func TestSpecPricingV1PhoneNumberCountryNullable(t *testing.T) {
	raw, err := os.ReadFile("testdata/voiceml-openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					Type any `json:"type"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	sch, ok := doc.Components.Schemas["PricingPhoneNumberCountry"]
	if !ok {
		t.Fatal("PricingPhoneNumberCountry missing from the fixture")
	}
	for _, name := range []string{"country", "iso_country", "phone_number_prices", "price_unit", "url"} {
		p, ok := sch.Properties[name]
		if !ok {
			t.Errorf("%s: missing", name)
			continue
		}
		types, _ := p.Type.([]any)
		hasNull := false
		for _, ty := range types {
			if ty == "null" {
				hasNull = true
			}
		}
		if !hasNull {
			t.Errorf("%s: type %v is not nullable", name, p.Type)
		}
	}
}
