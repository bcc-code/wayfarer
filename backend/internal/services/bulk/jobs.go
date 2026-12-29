package bulk

// BatchSize is the number of users to process in a single batch
const BatchSize = 100

// OperationType represents the type of bulk operation
type OperationType string

const (
	// Challenge operations
	OperationBulkEnrollChallenge   OperationType = "BULK_ENROLL_CHALLENGE"
	OperationBulkUnenrollChallenge OperationType = "BULK_UNENROLL_CHALLENGE"
	OperationBulkCompleteChallenge OperationType = "BULK_COMPLETE_CHALLENGE"
	OperationBulkPublishChallenge  OperationType = "BULK_PUBLISH_CHALLENGE"

	// Achievement operations
	OperationBulkAwardAchievement OperationType = "BULK_AWARD_ACHIEVEMENT"

	// Quiz session operations
	OperationBulkGrantQuizSessionAccess OperationType = "BULK_GRANT_QUIZ_SESSION_ACCESS"

	// Score adjustment operations
	OperationBulkScoreAdjustment OperationType = "BULK_SCORE_ADJUSTMENT"

	// Project operations
	OperationBulkAddUsersToProject OperationType = "BULK_ADD_USERS_TO_PROJECT"

	// Maintenance operations
	OperationFixMissingContentProgress OperationType = "FIX_MISSING_CONTENT_PROGRESS"
	OperationFixMissingStreakProgress  OperationType = "FIX_MISSING_STREAK_PROGRESS"
)

// BulkOperationParams is implemented by all typed bulk operation parameter structs.
// Each implementation returns its corresponding operation type.
type BulkOperationParams interface {
	OperationType() OperationType
}

// BulkEnrollChallengeParams contains parameters for bulk challenge enrollment
type BulkEnrollChallengeParams struct {
	ChallengeID string   `json:"challenge_id"`
	UserIDs     []string `json:"user_ids"`
}

func (p BulkEnrollChallengeParams) OperationType() OperationType {
	return OperationBulkEnrollChallenge
}

// BulkUnenrollChallengeParams contains parameters for bulk challenge unenrollment
type BulkUnenrollChallengeParams struct {
	ChallengeID string   `json:"challenge_id"`
	UserIDs     []string `json:"user_ids"`
}

func (p BulkUnenrollChallengeParams) OperationType() OperationType {
	return OperationBulkUnenrollChallenge
}

// BulkCompleteChallengeParams contains parameters for bulk challenge completion
type BulkCompleteChallengeParams struct {
	ChallengeID string   `json:"challenge_id"`
	UserIDs     []string `json:"user_ids"`
	CompletedAt string   `json:"completed_at,omitempty"` // RFC3339 timestamp
}

func (p BulkCompleteChallengeParams) OperationType() OperationType {
	return OperationBulkCompleteChallenge
}

// BulkPublishChallengeParams contains parameters for bulk challenge publishing
type BulkPublishChallengeParams struct {
	ChallengeIDs []string `json:"challenge_ids"`
	PublishedAt  string   `json:"published_at"` // RFC3339 timestamp
}

func (p BulkPublishChallengeParams) OperationType() OperationType {
	return OperationBulkPublishChallenge
}

// BulkAwardAchievementParams contains parameters for bulk achievement awarding
type BulkAwardAchievementParams struct {
	AchievementID string   `json:"achievement_id"`
	UserIDs       []string `json:"user_ids"`
	TeamID        string   `json:"team_id,omitempty"`
}

func (p BulkAwardAchievementParams) OperationType() OperationType {
	return OperationBulkAwardAchievement
}

// BulkGrantQuizSessionAccessParams contains parameters for bulk quiz session access granting
type BulkGrantQuizSessionAccessParams struct {
	SessionID       string   `json:"session_id"`
	UserIDs         []string `json:"user_ids,omitempty"`
	TeamIDs         []string `json:"team_ids,omitempty"`
	SuperTeamIDs    []string `json:"super_team_ids,omitempty"`
	ChurchIDs       []string `json:"church_ids,omitempty"`
	AllProjectUsers bool     `json:"all_project_users,omitempty"`
	ProjectID       string   `json:"project_id"`
	GrantedBy       string   `json:"granted_by"`
}

func (p BulkGrantQuizSessionAccessParams) OperationType() OperationType {
	return OperationBulkGrantQuizSessionAccess
}

// BulkScoreAdjustmentItem represents a single score adjustment for a user
type BulkScoreAdjustmentItem struct {
	UserID string `json:"user_id"`
	Points int32  `json:"points"`
	Reason string `json:"reason,omitempty"`
}

// BulkScoreAdjustmentParams contains parameters for bulk score adjustment
type BulkScoreAdjustmentParams struct {
	ProjectID   string                    `json:"project_id"`
	EventID     string                    `json:"event_id,omitempty"`
	Adjustments []BulkScoreAdjustmentItem `json:"adjustments"`
	AwardedBy   string                    `json:"awarded_by,omitempty"`
}

func (p BulkScoreAdjustmentParams) OperationType() OperationType {
	return OperationBulkScoreAdjustment
}

// BulkAddUsersToProjectParams contains parameters for adding users to a project.
// It stores the criteria rather than user IDs, so a retry picks up whoever is
// still missing. Nil bounds are open; both nil means all users.
type BulkAddUsersToProjectParams struct {
	ProjectID string `json:"project_id"`
	MinAge    *int32 `json:"min_age,omitempty"`
	MaxAge    *int32 `json:"max_age,omitempty"`
}

func (p BulkAddUsersToProjectParams) OperationType() OperationType {
	return OperationBulkAddUsersToProject
}

// FixMissingContentProgressParams contains parameters for fixing missing content progress
type FixMissingContentProgressParams struct {
	UserIDs []string `json:"user_ids"`
}

func (p FixMissingContentProgressParams) OperationType() OperationType {
	return OperationFixMissingContentProgress
}

// FixMissingStreakProgressParams contains parameters for fixing missing streak progress
type FixMissingStreakProgressParams struct {
	UserIDs []string `json:"user_ids"`
}

func (p FixMissingStreakProgressParams) OperationType() OperationType {
	return OperationFixMissingStreakProgress
}

// JobStatus represents the status of a bulk job
type JobStatus string

const (
	JobStatusPending    JobStatus = "PENDING"
	JobStatusProcessing JobStatus = "PROCESSING"
	JobStatusCompleted  JobStatus = "COMPLETED"
	JobStatusFailed     JobStatus = "FAILED"
)
