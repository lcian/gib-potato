package event

import "time"

const HelpObservationSchemaVersion = 1

type HelpObservationSource struct {
	WorkspaceID      string    `json:"workspace_id"`
	EventID          string    `json:"event_id"`
	MessageKey       string    `json:"message_key"`
	ContextKey       string    `json:"context_key,omitempty"`
	EventType        string    `json:"event_type"`
	ConversationType string    `json:"conversation_type"`
	OccurredAt       time.Time `json:"occurred_at"`
}

type HelpObservationAnalyzer struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type HelpObservationScores struct {
	Helpfulness float64 `json:"helpfulness"`
	Attribution float64 `json:"attribution"`
	Gratitude   float64 `json:"gratitude"`
	Resolution  float64 `json:"resolution"`
	Sentiment   float64 `json:"sentiment"`
	Directness  float64 `json:"directness"`
}

type HelpObservationCategory struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
}

type HelpObservationFeatures struct {
	DirectMention                      bool   `json:"direct_mention"`
	DirectReply                        bool   `json:"direct_reply"`
	PreviousMessageAuthor              bool   `json:"previous_message_author"`
	ThreadStarter                      bool   `json:"thread_starter"`
	ThreadParticipant                  bool   `json:"thread_participant"`
	ReactionTarget                     bool   `json:"reaction_target"`
	ExplicitCredit                     bool   `json:"explicit_credit"`
	GroupAttribution                   bool   `json:"group_attribution"`
	BeneficiaryStartedThread           bool   `json:"beneficiary_started_thread"`
	BeneficiaryAskedQuestion           bool   `json:"beneficiary_asked_question"`
	BeneficiaryExpressedBlocker        bool   `json:"beneficiary_expressed_blocker"`
	HelperRepliedAfterQuestion         bool   `json:"helper_replied_after_question"`
	BeneficiaryConfirmedResolution     bool   `json:"beneficiary_confirmed_resolution"`
	CandidateCount                     int    `json:"candidate_count"`
	ReplyDistance                      int    `json:"reply_distance"`
	MessagesBetweenHelpAndConfirmation int    `json:"messages_between_help_and_confirmation"`
	ContextMessageCount                int    `json:"context_message_count"`
	ContextParticipantCount            int    `json:"context_participant_count"`
	ReactionClass                      string `json:"reaction_class,omitempty"`
}

type HelpObservation struct {
	BeneficiarySlackUserID string                    `json:"beneficiary_slack_user_id"`
	HelperSlackUserID      string                    `json:"helper_slack_user_id"`
	PrimarySignal          string                    `json:"primary_signal"`
	Scores                 HelpObservationScores     `json:"scores"`
	Features               HelpObservationFeatures   `json:"features"`
	Categories             []HelpObservationCategory `json:"categories"`
}

type HelpObservationEvent struct {
	Type          PotalEventType          `json:"type"`
	SchemaVersion int                     `json:"schema_version"`
	Operation     string                  `json:"operation"`
	Source        HelpObservationSource   `json:"source"`
	Analyzer      HelpObservationAnalyzer `json:"analyzer"`
	Observations  []HelpObservation       `json:"observations"`
}

func NewHelpObservationEvent(
	source HelpObservationSource,
	analyzer HelpObservationAnalyzer,
	observations []HelpObservation,
) *HelpObservationEvent {
	return &HelpObservationEvent{
		Type:          helpObservation,
		SchemaVersion: HelpObservationSchemaVersion,
		Operation:     "upsert",
		Source:        source,
		Analyzer:      analyzer,
		Observations:  observations,
	}
}

func (e HelpObservationEvent) isValid() bool {
	if e.SchemaVersion != HelpObservationSchemaVersion ||
		e.Operation != "upsert" ||
		e.Source.WorkspaceID == "" ||
		e.Source.EventID == "" ||
		e.Source.MessageKey == "" ||
		e.Source.EventType == "" ||
		e.Source.ConversationType == "" ||
		e.Source.OccurredAt.IsZero() ||
		e.Analyzer.Name == "" ||
		e.Analyzer.Version == "" ||
		len(e.Observations) == 0 {
		return false
	}

	for _, observation := range e.Observations {
		if observation.BeneficiarySlackUserID == "" ||
			observation.HelperSlackUserID == "" ||
			observation.BeneficiarySlackUserID == observation.HelperSlackUserID ||
			observation.PrimarySignal == "" ||
			!observation.Scores.isValid() {
			return false
		}
		for _, category := range observation.Categories {
			if category.Name == "" || !unitScore(category.Confidence) {
				return false
			}
		}
	}

	return true
}

func (s HelpObservationScores) isValid() bool {
	return unitScore(s.Helpfulness) &&
		unitScore(s.Attribution) &&
		unitScore(s.Gratitude) &&
		unitScore(s.Resolution) &&
		s.Sentiment >= -1 && s.Sentiment <= 1 &&
		unitScore(s.Directness)
}

func unitScore(score float64) bool {
	return score >= 0 && score <= 1
}
