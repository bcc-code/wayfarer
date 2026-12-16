package translations

import "gopkg.in/guregu/null.v4"

// NameDescriptionTranslation is used for entities with name and description fields
// Used by: Events, Teams, SuperTeams, Streaks
type NameDescriptionTranslation struct {
	Name        string      `json:"name"`
	Description null.String `json:"description"`
}

// ProjectTranslation includes rules in addition to name and description
// Description and Rules are arrays of lines to preserve newlines in Phrase TMS
type ProjectTranslation struct {
	Name        string   `json:"name"`
	Description []string `json:"description"`
	Rules       []string `json:"rules"`
}

// ChallengeTranslation includes button_text and notification_text in addition to name and description
type ChallengeTranslation struct {
	Name             string      `json:"name"`
	Description      null.String `json:"description"`
	ButtonText       string      `json:"button_text"`
	NotificationText null.String `json:"notification_text"`
}

// AchievementTranslation includes multiple description variants
type AchievementTranslation struct {
	Name                 string      `json:"name"`
	DescriptionPending   string      `json:"description_pending"`
	DescriptionCompleted string      `json:"description_completed"`
	NotificationText     null.String `json:"notification_text"`
}

// ConsentTranslation includes title, short_text, and body
// Body is an array of lines to preserve newlines in Phrase TMS
type ConsentTranslation struct {
	Title     string   `json:"title"`
	ShortText string   `json:"short_text"`
	Body      []string `json:"body"`
}

// ProjectLinkTranslation covers a project's front-page links.
// Only the copy is translated — the URL and image are the same in every language.
type ProjectLinkTranslation struct {
	Title       string      `json:"title"`
	Description null.String `json:"description"`
}

// QuizTranslation includes nested questions and answers
type QuizTranslation struct {
	Name        string           `json:"name"`
	Description null.String      `json:"description"`
	Questions   []QuestionWithID `json:"questions,omitempty"`
}

// QuestionWithID represents a quiz question with its ID for tracking
type QuestionWithID struct {
	QuestionText string `json:"question_text"`
	// Omitted when empty, so questions without a description export unchanged
	Description null.String    `json:"description,omitzero"`
	ID          string         `json:"@id"` // Special field for Phrase to track question ID
	Answers     []AnswerWithID `json:"answers,omitempty"`
}

// AnswerWithID represents a quiz answer with its ID for tracking
type AnswerWithID struct {
	AnswerText string `json:"answer_text"`
	// Omitted when empty, so answers without a description export unchanged
	Description null.String `json:"description,omitzero"`
	ID          string      `json:"@id"` // Special field for Phrase to track answer ID
}
