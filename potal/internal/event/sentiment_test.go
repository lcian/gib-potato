package event

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

type conversationRepliesStub struct {
	messages []slack.Message
	err      error
}

func (s conversationRepliesStub) GetConversationRepliesContext(
	_ context.Context,
	_ *slack.GetConversationRepliesParameters,
) ([]slack.Message, bool, string, error) {
	return s.messages, false, "", s.err
}

func TestAnalyzeSentiment(t *testing.T) {
	tests := []struct {
		name string
		text string
		want sentimentSignals
	}{
		{
			name: "gratitude and resolution",
			text: "Thank you, that fixed it!",
			want: sentimentSignals{gratitude: true, resolution: true, sentiment: 1},
		},
		{
			name: "explicit credit",
			text: "Great catch, you helped us unblock the release",
			want: sentimentSignals{explicitCredit: true, sentiment: 1},
		},
		{
			name: "negative issue report",
			text: "This broken deployment is still failing",
			want: sentimentSignals{sentiment: -1},
		},
		{
			name: "neutral message",
			text: "The meeting starts at noon",
			want: sentimentSignals{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := analyzeSentiment(test.text)
			if diff := cmp.Diff(test.want, got, cmp.AllowUnexported(sentimentSignals{})); diff != "" {
				t.Errorf("analyzeSentiment() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestProcessSentimentObservationFromMention(t *testing.T) {
	e := &slackevents.MessageEvent{
		User:           "U1111",
		Text:           "Thanks <@U2222>, that fixed the deployment!",
		TimeStamp:      "1786951200.000100",
		EventTimeStamp: "1786951200.000200",
		Channel:        "C1111",
		ChannelType:    "channel",
	}

	got := ProcessSentimentObservation(
		context.Background(),
		e,
		"T1111",
		"Ev1111",
		"secret",
		nil,
	)
	if got == nil {
		t.Fatal("expected help observation")
	}
	if len(got.Observations) != 1 {
		t.Fatalf("expected one observation, got %d", len(got.Observations))
	}

	observation := got.Observations[0]
	if observation.BeneficiarySlackUserID != "U1111" {
		t.Errorf("unexpected beneficiary: %s", observation.BeneficiarySlackUserID)
	}
	if observation.HelperSlackUserID != "U2222" {
		t.Errorf("unexpected helper: %s", observation.HelperSlackUserID)
	}
	if observation.PrimarySignal != "resolution_confirmation" {
		t.Errorf("unexpected primary signal: %s", observation.PrimarySignal)
	}
	if !observation.Features.DirectMention || !observation.Features.BeneficiaryConfirmedResolution {
		t.Errorf("unexpected features: %#v", observation.Features)
	}
	if len(observation.Categories) != 1 || observation.Categories[0].Name != "deployment" {
		t.Errorf("unexpected categories: %#v", observation.Categories)
	}
	if got.Source.MessageKey == "" || got.Source.ContextKey == "" {
		t.Error("expected hashed source keys")
	}

	body, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal observation: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal observation: %v", err)
	}
	if _, ok := payload["text"]; ok {
		t.Fatal("observation payload must not contain message text")
	}
}

func TestProcessSentimentObservationAttributesThreadReply(t *testing.T) {
	e := &slackevents.MessageEvent{
		User:            "U1111",
		Text:            "Thanks, that worked!",
		TimeStamp:       "1786951202.000100",
		EventTimeStamp:  "1786951202.000200",
		ThreadTimeStamp: "1786951200.000100",
		Channel:         "C1111",
		ChannelType:     "channel",
	}
	messages := []slack.Message{
		{Msg: slack.Msg{User: "U1111", Text: "Can someone help debug this error?", Timestamp: "1786951200.000100"}},
		{Msg: slack.Msg{User: "U2222", Text: "Try changing the deployment configuration", Timestamp: "1786951201.000100", ThreadTimestamp: "1786951200.000100"}},
		{Msg: slack.Msg{User: "U1111", Text: e.Text, Timestamp: e.TimeStamp, ThreadTimestamp: e.ThreadTimeStamp}},
	}

	got := ProcessSentimentObservation(
		context.Background(),
		e,
		"T1111",
		"Ev1111",
		"secret",
		conversationRepliesStub{messages: messages},
	)
	if got == nil {
		t.Fatal("expected help observation")
	}

	observation := got.Observations[0]
	if observation.HelperSlackUserID != "U2222" {
		t.Errorf("unexpected helper: %s", observation.HelperSlackUserID)
	}
	if !observation.Features.DirectReply || !observation.Features.BeneficiaryAskedQuestion {
		t.Errorf("unexpected features: %#v", observation.Features)
	}
	if observation.Features.ReplyDistance != 1 {
		t.Errorf("unexpected reply distance: %d", observation.Features.ReplyDistance)
	}
}

func TestProcessSentimentObservationSkipsUnsafeOrUnattributedMessages(t *testing.T) {
	base := slackevents.MessageEvent{
		User:           "U1111",
		Text:           "Thanks, that fixed it!",
		TimeStamp:      "1786951200.000100",
		EventTimeStamp: "1786951200.000200",
		Channel:        "C1111",
		ChannelType:    "channel",
	}

	tests := []struct {
		name      string
		mutate    func(*slackevents.MessageEvent)
		secret    string
		workspace string
		eventID   string
		client    conversationRepliesClient
	}{
		{name: "no attribution", mutate: func(*slackevents.MessageEvent) {}, secret: "secret", workspace: "T1111", eventID: "Ev1111"},
		{name: "bot", mutate: func(e *slackevents.MessageEvent) { e.BotID = "B1111" }, secret: "secret", workspace: "T1111", eventID: "Ev1111"},
		{name: "edit", mutate: func(e *slackevents.MessageEvent) { e.SubType = slack.MsgSubTypeMessageChanged }, secret: "secret", workspace: "T1111", eventID: "Ev1111"},
		{name: "direct message", mutate: func(e *slackevents.MessageEvent) { e.ChannelType = "im" }, secret: "secret", workspace: "T1111", eventID: "Ev1111"},
		{name: "missing secret", mutate: func(e *slackevents.MessageEvent) { e.Text += " <@U2222>" }, workspace: "T1111", eventID: "Ev1111"},
		{name: "thread fetch failure without mention", mutate: func(e *slackevents.MessageEvent) { e.ThreadTimeStamp = e.TimeStamp }, secret: "secret", workspace: "T1111", eventID: "Ev1111", client: conversationRepliesStub{err: errors.New("failed")}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := base
			test.mutate(&e)
			got := ProcessSentimentObservation(context.Background(), &e, test.workspace, test.eventID, test.secret, test.client)
			if got != nil {
				t.Fatalf("expected message to be skipped, got %#v", got)
			}
		})
	}
}

func TestSlackTimestamp(t *testing.T) {
	got, ok := slackTimestamp("1786951200.250000")
	if !ok {
		t.Fatal("expected timestamp to parse")
	}
	want := time.Unix(1786951200, 250000000).UTC()
	if !got.Equal(want) {
		t.Fatalf("unexpected timestamp: %s", got)
	}
}
