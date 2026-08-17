package event

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/getsentry/gib-potato/internal/utils"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
)

const (
	helpfulnessAnalyzerName    = "sentiment-rules"
	helpfulnessAnalyzerVersion = "1.0.0"
)

var gratitudePhrases = []string{
	"thank you", "thanks", "thank u", "thx", "ty ", "appreciate", "grateful",
	"much obliged", "cheers", "lifesaver", "saved my day", "saved me",
}

var resolutionPhrases = []string{
	"fixed", "solved", "worked", "works now", "working now", "did the trick", "unblocked", "resolved",
	"got it working", "issue is gone", "problem is gone",
}

var creditPhrases = []string{
	"helped me", "helped us", "for helping", "great job", "great work", "good work", "nice work",
	"awesome work", "well done", "great catch", "good catch", "nice catch", "kudos", "shoutout",
	"shout out", "props to", "couldn't have done", "could not have done",
}

var positiveWords = map[string]struct{}{
	"amazing": {}, "awesome": {}, "excellent": {}, "fantastic": {}, "fixed": {}, "good": {},
	"great": {}, "helpful": {}, "love": {}, "nice": {}, "perfect": {}, "resolved": {},
	"solved": {}, "success": {}, "thanks": {}, "unblocked": {}, "wonderful": {}, "works": {},
}

var negativeWords = map[string]struct{}{
	"bad": {}, "blocked": {}, "broken": {}, "failed": {}, "failing": {}, "failure": {},
	"frustrated": {}, "issue": {}, "problem": {}, "stuck": {}, "terrible": {}, "wrong": {},
}

var helpCategories = []struct {
	name     string
	keywords []string
}{
	{"incident_response", []string{"incident", "outage", "on-call", "oncall", "sev", "production down"}},
	{"code_review", []string{"code review", "pull request", " pr ", "review", "reviewed"}},
	{"deployment", []string{"deploy", "deployment", "release", "rollback", "production"}},
	{"debugging", []string{"bug", "debug", "error", "exception", "failed", "failure", "fix", "issue", "stack trace"}},
	{"testing", []string{"test", "tests", "testing", "spec", "flaky"}},
	{"documentation", []string{"docs", "documentation", "readme", "runbook"}},
	{"access_or_permissions", []string{"access", "permission", "permissions", "role", "login"}},
	{"onboarding", []string{"onboarding", "onboard", "new starter", "new hire"}},
	{"design_feedback", []string{"design", "figma", "ux", "ui"}},
	{"planning", []string{"plan", "planning", "roadmap", "scope", "estimate"}},
}

type conversationRepliesClient interface {
	GetConversationRepliesContext(
		ctx context.Context,
		params *slack.GetConversationRepliesParameters,
	) (msgs []slack.Message, hasMore bool, nextCursor string, err error)
}

type sentimentSignals struct {
	gratitude      bool
	resolution     bool
	explicitCredit bool
	sentiment      float64
}

// ProcessSentimentObservation analyzes Slack text in memory and returns only derived help signals.
func ProcessSentimentObservation(
	ctx context.Context,
	e *slackevents.MessageEvent,
	workspaceID string,
	eventID string,
	hashSecret string,
	sc conversationRepliesClient,
) *HelpObservationEvent {
	if e == nil || workspaceID == "" || eventID == "" || hashSecret == "" ||
		e.User == "" || e.BotID != "" || e.SubType != "" || e.ChannelType == "im" {
		return nil
	}

	signals := analyzeSentiment(e.Text)
	if !signals.isHelpSignal() {
		return nil
	}

	messages := []slack.Message{{Msg: slack.Msg{
		User:            e.User,
		Text:            e.Text,
		Timestamp:       e.TimeStamp,
		ThreadTimestamp: e.ThreadTimeStamp,
	}}}
	if e.ThreadTimeStamp != "" && sc != nil {
		replies, _, _, err := sc.GetConversationRepliesContext(ctx, &slack.GetConversationRepliesParameters{
			ChannelID: e.Channel,
			Timestamp: e.ThreadTimeStamp,
			Limit:     100,
		})
		if err == nil && len(replies) > 0 {
			messages = replies
		}
	}

	candidates, directlyMentioned := helperCandidates(e, messages)
	if len(candidates) == 0 {
		return nil
	}

	occurredAt, ok := slackTimestamp(e.EventTimeStamp)
	if !ok {
		occurredAt, ok = slackTimestamp(e.TimeStamp)
	}
	if !ok {
		return nil
	}

	contextText := joinMessageText(messages)
	category := analyzeCategory(contextText)
	questionIndex := beneficiaryQuestionIndex(messages, e.User, e.TimeStamp)
	questionAsked := questionIndex >= 0
	beneficiaryStartedThread := firstHumanAuthor(messages) == e.User
	participants := participantCount(messages)
	observations := make([]HelpObservation, 0, len(candidates))

	for _, candidate := range candidates {
		directMention := directlyMentioned[candidate]
		directReply := !directMention && previousHumanAuthor(messages, e.User, e.TimeStamp) == candidate
		directness := 0.85
		attribution := 0.8
		if directMention {
			directness = 1
			attribution = 0.98
		}
		if len(candidates) > 1 {
			attribution = math.Max(0.5, attribution/float64(len(candidates)))
		}

		helpfulness := 0.65
		primarySignal := "positive_sentiment"
		if signals.gratitude {
			helpfulness = 0.78
			primarySignal = "explicit_gratitude"
		}
		if signals.resolution {
			helpfulness = 0.9
			primarySignal = "resolution_confirmation"
		}
		if signals.explicitCredit {
			helpfulness = 0.95
			primarySignal = "explicit_credit"
		}
		if signals.gratitude && signals.resolution {
			helpfulness = math.Min(1, helpfulness+0.05)
		}

		categories := []HelpObservationCategory{}
		if category.Name != "" {
			categories = append(categories, category)
		}

		candidateDistance := replyDistance(messages, candidate, e.TimeStamp)
		observations = append(observations, HelpObservation{
			BeneficiarySlackUserID: e.User,
			HelperSlackUserID:      candidate,
			PrimarySignal:          primarySignal,
			Scores: HelpObservationScores{
				Helpfulness: helpfulness,
				Attribution: attribution,
				Gratitude:   boolScore(signals.gratitude),
				Resolution:  boolScore(signals.resolution),
				Sentiment:   signals.sentiment,
				Directness:  directness,
			},
			Features: HelpObservationFeatures{
				DirectMention:                      directMention,
				DirectReply:                        directReply,
				PreviousMessageAuthor:              directReply,
				ThreadStarter:                      firstHumanAuthor(messages) == candidate,
				ThreadParticipant:                  e.ThreadTimeStamp != "",
				ExplicitCredit:                     signals.explicitCredit,
				GroupAttribution:                   len(candidates) > 1,
				BeneficiaryStartedThread:           beneficiaryStartedThread,
				BeneficiaryAskedQuestion:           questionAsked,
				BeneficiaryExpressedBlocker:        beneficiaryExpressedBlocker(messages, e.User, e.TimeStamp),
				HelperRepliedAfterQuestion:         candidateRepliedAfter(messages, candidate, questionIndex, e.TimeStamp),
				BeneficiaryConfirmedResolution:     signals.resolution,
				CandidateCount:                     len(candidates),
				ReplyDistance:                      candidateDistance,
				MessagesBetweenHelpAndConfirmation: max(0, candidateDistance-1),
				ContextMessageCount:                len(messages),
				ContextParticipantCount:            participants,
			},
			Categories: categories,
		})
	}

	contextTimestamp := e.ThreadTimeStamp
	if contextTimestamp == "" {
		contextTimestamp = e.TimeStamp
	}

	observationEvent := NewHelpObservationEvent(
		HelpObservationSource{
			WorkspaceID:      workspaceID,
			EventID:          eventID,
			MessageKey:       observationKey(hashSecret, workspaceID, e.Channel, e.TimeStamp),
			ContextKey:       observationKey(hashSecret, workspaceID, e.Channel, contextTimestamp),
			EventType:        "message",
			ConversationType: conversationType(e.ChannelType),
			OccurredAt:       occurredAt,
		},
		HelpObservationAnalyzer{
			Name:    helpfulnessAnalyzerName,
			Version: helpfulnessAnalyzerVersion,
		},
		observations,
	)
	if !observationEvent.isValid() {
		return nil
	}

	return observationEvent
}

func analyzeSentiment(text string) sentimentSignals {
	normalized := normalizeText(text)
	gratitude := containsPhrase(normalized, gratitudePhrases)
	resolution := containsPhrase(normalized, resolutionPhrases)
	explicitCredit := containsPhrase(normalized, creditPhrases)

	positive := 0
	negative := 0
	for _, word := range strings.FieldsFunc(normalized, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		if _, ok := positiveWords[word]; ok {
			positive++
		}
		if _, ok := negativeWords[word]; ok {
			negative++
		}
	}
	if gratitude {
		positive += 2
	}
	if resolution {
		positive += 2
	}
	if explicitCredit {
		positive += 2
	}

	sentiment := 0.0
	if positive+negative > 0 {
		sentiment = float64(positive-negative) / float64(positive+negative)
	}

	return sentimentSignals{
		gratitude:      gratitude,
		resolution:     resolution,
		explicitCredit: explicitCredit,
		sentiment:      sentiment,
	}
}

func (s sentimentSignals) isHelpSignal() bool {
	return s.gratitude || s.resolution || s.explicitCredit || s.sentiment >= 0.5
}

func helperCandidates(e *slackevents.MessageEvent, messages []slack.Message) ([]string, map[string]bool) {
	mentioned := map[string]bool{}
	for _, user := range utils.MessageReceivers(e.Text) {
		if user != e.User {
			mentioned[user] = true
		}
	}

	candidates := make([]string, 0, len(mentioned)+1)
	for user := range mentioned {
		candidates = append(candidates, user)
	}
	if len(candidates) == 0 {
		if previous := previousHumanAuthor(messages, e.User, e.TimeStamp); previous != "" {
			candidates = append(candidates, previous)
		}
	}
	sort.Strings(candidates)

	return candidates, mentioned
}

func previousHumanAuthor(messages []slack.Message, beneficiary string, currentTimestamp string) string {
	previous := ""
	for _, message := range messages {
		if message.Timestamp == currentTimestamp {
			break
		}
		if message.User != "" && message.User != beneficiary && message.BotID == "" {
			previous = message.User
		}
	}
	return previous
}

func beneficiaryQuestionIndex(messages []slack.Message, beneficiary string, currentTimestamp string) int {
	for index, message := range messages {
		if message.Timestamp == currentTimestamp {
			break
		}
		if message.User == beneficiary && isQuestion(message.Text) {
			return index
		}
	}
	return -1
}

func beneficiaryExpressedBlocker(messages []slack.Message, beneficiary string, currentTimestamp string) bool {
	for _, message := range messages {
		if message.Timestamp == currentTimestamp {
			break
		}
		if message.User == beneficiary && containsPhrase(normalizeText(message.Text), []string{
			"blocked", "broken", "can't", "cannot", "failing", "need help", "stuck",
		}) {
			return true
		}
	}
	return false
}

func candidateRepliedAfter(
	messages []slack.Message,
	candidate string,
	afterIndex int,
	currentTimestamp string,
) bool {
	if afterIndex < 0 {
		return false
	}
	for index, message := range messages {
		if message.Timestamp == currentTimestamp {
			break
		}
		if index > afterIndex && message.User == candidate {
			return true
		}
	}
	return false
}

func firstHumanAuthor(messages []slack.Message) string {
	for _, message := range messages {
		if message.User != "" && message.BotID == "" {
			return message.User
		}
	}
	return ""
}

func replyDistance(messages []slack.Message, candidate string, currentTimestamp string) int {
	currentIndex := -1
	candidateIndex := -1
	for index, message := range messages {
		if message.Timestamp == currentTimestamp {
			currentIndex = index
			break
		}
		if message.User == candidate {
			candidateIndex = index
		}
	}
	if currentIndex < 0 || candidateIndex < 0 {
		return 0
	}
	return currentIndex - candidateIndex
}

func participantCount(messages []slack.Message) int {
	participants := map[string]struct{}{}
	for _, message := range messages {
		if message.User != "" && message.BotID == "" {
			participants[message.User] = struct{}{}
		}
	}
	return len(participants)
}

func joinMessageText(messages []slack.Message) string {
	var text strings.Builder
	for _, message := range messages {
		text.WriteString(" ")
		text.WriteString(message.Text)
	}
	return text.String()
}

func analyzeCategory(text string) HelpObservationCategory {
	normalized := " " + normalizeText(text) + " "
	bestName := ""
	bestMatches := 0
	for _, category := range helpCategories {
		matches := 0
		for _, keyword := range category.keywords {
			if strings.Contains(normalized, keyword) {
				matches++
			}
		}
		if matches > bestMatches {
			bestName = category.name
			bestMatches = matches
		}
	}
	if bestName == "" {
		return HelpObservationCategory{}
	}

	confidence := math.Min(0.95, 0.65+float64(bestMatches-1)*0.1)
	return HelpObservationCategory{Name: bestName, Confidence: confidence}
}

func isQuestion(text string) bool {
	normalized := normalizeText(text)
	return strings.Contains(text, "?") || containsPhrase(normalized, []string{
		"can anyone", "can someone", "could anyone", "could someone", "does anyone", "how do", "how can",
		"need help", "stuck", "what is", "why is",
	})
}

func normalizeText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

func containsPhrase(text string, phrases []string) bool {
	for _, phrase := range phrases {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func slackTimestamp(timestamp string) (timeValue time.Time, ok bool) {
	seconds, err := strconv.ParseFloat(timestamp, 64)
	if err != nil || seconds <= 0 {
		return time.Time{}, false
	}
	whole, fraction := math.Modf(seconds)
	return time.Unix(int64(whole), int64(fraction*float64(time.Second))).UTC(), true
}

func observationKey(secret string, parts ...string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	if _, err := mac.Write([]byte(strings.Join(parts, "\x00"))); err != nil {
		return ""
	}
	return "hmac:" + hex.EncodeToString(mac.Sum(nil))
}

func conversationType(channelType string) string {
	switch channelType {
	case "channel":
		return "public_channel"
	case "group":
		return "private_channel"
	case "mpim":
		return "multiparty_direct_message"
	default:
		return "unknown"
	}
}

func boolScore(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
