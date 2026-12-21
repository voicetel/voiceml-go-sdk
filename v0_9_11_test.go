package voiceml_test

import (
	"context"
	"testing"

	voiceml "github.com/voicetel/voiceml-go-sdk"
)

func TestOpenAPI0911RequestFields(t *testing.T) {
	c, calls := threeHosts(t)
	ctx := context.Background()
	acct := "/2010-04-01/Accounts/" + testAccountSid

	*calls = nil
	_, err := c.Calls.Update(ctx, "CA1", voiceml.UpdateCallParams{TimeLimit: voiceml.Int(90)})
	if err != nil {
		t.Fatal(err)
	}
	assertWire(t, "update call body", (*calls)[0].uri, acct+"/Calls/CA1.json")
	assertWire(t, "update call body", (*calls)[0].body, "TimeLimit=90")

	*calls = nil
	_, err = c.Conferences.CreateParticipant(ctx, "CF1", voiceml.CreateParticipantParams{
		From: "+14155550100", To: "+14155550101", Byoc: voiceml.String("BY0123456789abcdef0123456789abcdef"),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertWire(t, "participant body", (*calls)[0].body,
		"Byoc=BY0123456789abcdef0123456789abcdef&From=%2B14155550100&To=%2B14155550101")

	*calls = nil
	_, err = c.Messages.CreateFeedback(ctx, "SM1", voiceml.CreateMessageFeedbackParams{Outcome: "unconfirmed"})
	if err != nil {
		t.Fatal(err)
	}
	assertWire(t, "feedback body", (*calls)[0].body, "Outcome=unconfirmed")
}
