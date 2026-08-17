package event

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewHelpObservationEvent(t *testing.T) {
	event := NewHelpObservationEvent(
		HelpObservationSource{
			WorkspaceID:      "T1111",
			EventID:          "Ev1111",
			MessageKey:       "hmac:message",
			ContextKey:       "hmac:thread",
			EventType:        "message",
			ConversationType: "public_channel",
			OccurredAt:       time.Date(2026, time.August, 17, 10, 0, 0, 0, time.UTC),
		},
		HelpObservationAnalyzer{
			Name:    "helpfulness",
			Version: "1.0.0",
		},
		[]HelpObservation{
			{
				BeneficiarySlackUserID: "U1111",
				HelperSlackUserID:      "U2222",
				PrimarySignal:          "explicit_gratitude",
				Scores: HelpObservationScores{
					Helpfulness: 0.9,
					Attribution: 1,
					Gratitude:   1,
					Resolution:  0.7,
					Sentiment:   0.8,
					Directness:  1,
				},
				Features: HelpObservationFeatures{
					DirectMention: true,
				},
				Categories: []HelpObservationCategory{
					{Name: "debugging", Confidence: 0.85},
				},
			},
		},
	)

	if !event.isValid() {
		t.Fatal("expected event to be valid")
	}

	body, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}

	if payload["type"] != "help_observation" {
		t.Fatalf("unexpected event type: %v", payload["type"])
	}
	if _, ok := payload["text"]; ok {
		t.Fatal("help observation payload must not contain message text")
	}
}

func TestHelpObservationEventRejectsOutOfRangeScore(t *testing.T) {
	event := NewHelpObservationEvent(
		HelpObservationSource{
			WorkspaceID:      "T1111",
			EventID:          "Ev1111",
			MessageKey:       "hmac:message",
			EventType:        "message",
			ConversationType: "public_channel",
			OccurredAt:       time.Now(),
		},
		HelpObservationAnalyzer{Name: "helpfulness", Version: "1.0.0"},
		[]HelpObservation{
			{
				BeneficiarySlackUserID: "U1111",
				HelperSlackUserID:      "U2222",
				PrimarySignal:          "explicit_gratitude",
				Scores: HelpObservationScores{
					Helpfulness: 1.1,
					Attribution: 1,
					Gratitude:   1,
					Resolution:  1,
					Sentiment:   1,
					Directness:  1,
				},
				Features:   HelpObservationFeatures{},
				Categories: []HelpObservationCategory{},
			},
		},
	)

	if event.isValid() {
		t.Fatal("expected event to be invalid")
	}
}
